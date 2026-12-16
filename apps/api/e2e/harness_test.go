package e2e

// Base del e2e real (DAS §9, issue #13): compila cmd/api con -cover, lo levanta como
// proceso aparte contra una base PostgreSQL nueva y le habla por HTTP. Requiere
// TEST_DATABASE_URL (ver internal/store/pruebapg); sin ella las pruebas se omiten.
//
// Cobertura: `pnpm test:e2e:api:cobertura` (scripts/cobertura-api.sh) compila la API con
// -cover, la pasa en API_E2E_BINARIO y junta los datos en GOCOVERDIR. Esta base usa ese
// mismo binario y ese mismo directorio, así su cobertura llega a apps/api/coverage.out.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/pruebajwt"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/store/pruebapg"
)

// actorGolden es el sub del JWT de prueba con que el escenario hace los cambios.
const actorGolden = "7a1c2e9d-3b4f-4c5a-8d6e-0f1a2b3c4d5e"

var actualizarGolden = flag.Bool("actualizar", false, "reescribe los archivos golden de e2e/testdata")

var (
	compilarUnaVez sync.Once
	dirBinario     string
	rutaBinario    string
	errCompilar    error
)

func TestMain(m *testing.M) {
	flag.Parse()
	codigo := m.Run()
	if dirBinario != "" {
		_ = os.RemoveAll(dirBinario)
	}
	os.Exit(codigo)
}

// binarioAPI usa el binario de API_E2E_BINARIO o, si no viene, compila cmd/api con -cover
// una sola vez por ejecución de las pruebas.
func binarioAPI(t *testing.T) string {
	t.Helper()
	if binario := os.Getenv("API_E2E_BINARIO"); binario != "" {
		return binario
	}
	compilarUnaVez.Do(func() {
		dirBinario, errCompilar = os.MkdirTemp("", "formularios-e2e-")
		if errCompilar != nil {
			return
		}
		rutaBinario = filepath.Join(dirBinario, "api")
		cmd := exec.Command("go", "build", "-cover", "-o", rutaBinario, "./cmd/api")
		cmd.Dir = ".." // apps/api
		var salida bytes.Buffer
		cmd.Stdout, cmd.Stderr = &salida, &salida
		if err := cmd.Run(); err != nil {
			errCompilar = fmt.Errorf("compilar la API: %w\n%s", err, salida.String())
		}
	})
	require.NoError(t, errCompilar)
	return rutaBinario
}

// apiReal es una instancia del binario de la API levantada para una prueba.
type apiReal struct {
	t       *testing.T
	url     string
	cliente *http.Client
	logs    *bufferSeguro
	emisor  *pruebajwt.Emisor
	token   string
	pool    *pgxpool.Pool // misma base de la API, para preparar o revisar el escenario
}

// levantarAPI arranca el binario con la configuración del DAS §5 en la zona horaria dada,
// contra una base nueva con las migraciones aplicadas, y lo apaga al terminar la prueba.
func levantarAPI(t *testing.T, zona string) *apiReal {
	t.Helper()
	if os.Getenv(pruebapg.VariableEntorno) == "" {
		t.Skipf("se omite: defina %s para el e2e contra PostgreSQL real", pruebapg.VariableEntorno)
	}
	binario := binarioAPI(t)
	pool := pruebapg.NuevaBase(t)
	puerto := puertoLibre(t)

	dirCobertura := os.Getenv("GOCOVERDIR")
	if dirCobertura == "" {
		dirCobertura = t.TempDir()
	}

	// JWKS de prueba (internal/pruebajwt): la API valida el JWT como con usuarios-roles.
	emisor := pruebajwt.Nuevo(t, "e2e-golden")
	jwks := httptest.NewServer(emisor)
	t.Cleanup(jwks.Close)

	logs := &bufferSeguro{}
	cmd := exec.Command(binario)
	cmd.Env = append(os.Environ(),
		"API_PORT="+puerto,
		"API_ENV=test",
		"DATABASE_URL="+pool.Config().ConnString(),
		"AUTH_JWKS_URL="+jwks.URL,
		"FRONTEND_URL=http://localhost:5140",
		"TZ="+zona,
		"GOCOVERDIR="+dirCobertura,
	)
	cmd.Stdout, cmd.Stderr = logs, logs
	require.NoError(t, cmd.Start())

	terminado := make(chan error, 1)
	go func() { terminado <- cmd.Wait() }()
	t.Cleanup(func() {
		// SIGINT: apagado ordenado, así el binario escribe su cobertura al salir.
		_ = cmd.Process.Signal(os.Interrupt)
		select {
		case <-terminado:
		case <-time.After(15 * time.Second):
			_ = cmd.Process.Kill()
			t.Errorf("la API no se apagó a tiempo; logs:\n%s", logs.String())
		}
	})

	a := &apiReal{
		t:       t,
		url:     "http://127.0.0.1:" + puerto,
		cliente: &http.Client{Timeout: 10 * time.Second},
		logs:    logs,
		emisor:  emisor,
		token:   emisor.Firmar(t, pruebajwt.Claims(actorGolden, "formularios:administrar")),
		pool:    pool,
	}
	a.esperarDisponible(terminado)
	return a
}

// firmar emite un JWT RS256 válido para otro actor y conjunto de permisos en el mismo JWKS.
func (a *apiReal) firmar(sub string, permisos ...string) string {
	a.t.Helper()
	return a.emisor.Firmar(a.t, pruebajwt.Claims(sub, permisos...))
}

// esperarDisponible espera hasta que /readyz responda 200 (PostgreSQL contesta).
func (a *apiReal) esperarDisponible(terminado <-chan error) {
	a.t.Helper()
	limite := time.Now().Add(20 * time.Second)
	for time.Now().Before(limite) {
		select {
		case err := <-terminado:
			a.t.Fatalf("la API terminó al arrancar (%v); logs:\n%s", err, a.logs.String())
		default:
		}
		resp, err := a.cliente.Get(a.url + "/readyz")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	a.t.Fatalf("la API no quedó disponible; logs:\n%s", a.logs.String())
}

// respuestaHTTP es lo que el escenario necesita de cada respuesta.
type respuestaHTTP struct {
	Estado int
	Tipo   string
	Cuerpo map[string]any
}

// pedir envía una petición con X-Request-Id y cuerpo JSON opcional usando el token por defecto.
func (a *apiReal) pedir(metodo, ruta, requestID string, cuerpo any) respuestaHTTP {
	return a.pedirConToken(a.token, metodo, ruta, requestID, cuerpo)
}

// pedirConToken envía una petición con un JWT específico, X-Request-Id y cuerpo JSON opcional.
func (a *apiReal) pedirConToken(token, metodo, ruta, requestID string, cuerpo any) respuestaHTTP {
	a.t.Helper()
	var lector io.Reader
	if cuerpo != nil {
		datos, err := json.Marshal(cuerpo)
		require.NoError(a.t, err)
		lector = bytes.NewReader(datos)
	}
	req, err := http.NewRequestWithContext(context.Background(), metodo, a.url+ruta, lector)
	require.NoError(a.t, err)
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if requestID != "" {
		req.Header.Set("X-Request-Id", requestID)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := a.cliente.Do(req)
	require.NoError(a.t, err)
	defer resp.Body.Close()
	crudo, err := io.ReadAll(resp.Body)
	require.NoError(a.t, err)
	r := respuestaHTTP{Estado: resp.StatusCode, Tipo: resp.Header.Get("Content-Type")}
	if len(crudo) > 0 && strings.Contains(r.Tipo, "json") {
		require.NoError(a.t, json.Unmarshal(crudo, &r.Cuerpo), string(crudo))
	}
	return r
}

// enParalelo lanza n peticiones a la vez y devuelve cuántas terminaron con cada estado.
func (a *apiReal) enParalelo(n int, fn func(i int) int) map[int]int {
	a.t.Helper()
	estados := make([]int, n)
	var listos, wg sync.WaitGroup
	listos.Add(1)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			listos.Wait()
			estados[i] = fn(i)
		}()
	}
	listos.Done()
	wg.Wait()
	conteo := map[int]int{}
	for _, e := range estados {
		conteo[e]++
	}
	return conteo
}

// reporte arma el resultado determinista del escenario: sin UUID ni fechas reales.
type reporte struct {
	titulo string
	pasos  []string
	extras []string
	alias  map[string]string
	usos   map[string]int
}

var patronUUID = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

func nuevoReporte(titulo string) *reporte {
	return &reporte{titulo: titulo, alias: map[string]string{}, usos: map[string]int{}}
}

// nombrar asigna un alias estable (prefijo + correlativo) a un UUID real.
func (r *reporte) nombrar(id, prefijo string) string {
	if a, ok := r.alias[id]; ok {
		return a
	}
	r.usos[prefijo]++
	a := fmt.Sprintf("%s%d", prefijo, r.usos[prefijo])
	r.alias[id] = a
	return a
}

// normalizar reemplaza los UUID conocidos por su alias y los desconocidos por {uuid}.
func (r *reporte) normalizar(texto string) string {
	return patronUUID.ReplaceAllStringFunc(texto, func(id string) string {
		if a, ok := r.alias[id]; ok {
			return a
		}
		return "{uuid}"
	})
}

func (r *reporte) paso(descripcion, metodo, ruta string, estado any, resultado string) {
	r.pasos = append(r.pasos, fmt.Sprintf("| %d | %s | `%s %s` | %v | %s |",
		len(r.pasos)+1, descripcion, metodo, r.normalizar(ruta), estado, r.normalizar(resultado)))
}

func (r *reporte) seccion(titulo string, lineas ...string) {
	r.extras = append(r.extras, "", "## "+titulo, "")
	for _, l := range lineas {
		r.extras = append(r.extras, r.normalizar(l))
	}
}

func (r *reporte) String() string {
	lineas := []string{
		"# " + r.titulo, "",
		"Generado por `apps/api/e2e`. No editar a mano: `go test ./e2e/ -run TestE2E -actualizar`.", "",
		"| # | Paso | Petición | Estado | Resultado |",
		"| --- | --- | --- | --- | --- |",
	}
	lineas = append(lineas, r.pasos...)
	lineas = append(lineas, r.extras...)
	return strings.Join(lineas, "\n") + "\n"
}

// compararConGolden compara el reporte con e2e/testdata/<nombre>.golden.md, o lo
// reescribe con -actualizar.
func compararConGolden(t *testing.T, nombre, obtenido string) {
	t.Helper()
	ruta := filepath.Join("testdata", nombre+".golden.md")
	if *actualizarGolden {
		require.NoError(t, os.WriteFile(ruta, []byte(obtenido), 0o644))
		return
	}
	esperado, err := os.ReadFile(ruta)
	if errors.Is(err, os.ErrNotExist) {
		t.Fatalf("falta %s: genérelo con -actualizar y revíselo antes de commitear", ruta)
	}
	require.NoError(t, err)
	require.Equal(t, string(esperado), obtenido, "el reporte difiere del golden %s", ruta)
}

// conteo resume un mapa estado -> cantidad como "201×1, 409×19", ordenado por estado.
func conteo(c map[int]int) string {
	estados := make([]int, 0, len(c))
	for e := range c {
		estados = append(estados, e)
	}
	sort.Ints(estados)
	partes := make([]string, 0, len(estados))
	for _, e := range estados {
		partes = append(partes, fmt.Sprintf("%d×%d", e, c[e]))
	}
	return strings.Join(partes, ", ")
}

func puertoLibre(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer l.Close()
	return fmt.Sprint(l.Addr().(*net.TCPAddr).Port)
}

// bufferSeguro guarda los logs del proceso, que se escriben desde otra goroutine.
type bufferSeguro struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *bufferSeguro) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *bufferSeguro) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
