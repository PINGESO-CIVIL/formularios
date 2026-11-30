package e2e

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// iniciarBinario arranca una API instrumentada por escenario para aislar su estado.
func iniciarBinario(t *testing.T, binario string) *cliente {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	require.NotEmpty(t, base, "TEST_DATABASE_URL es obligatorio para ejecutar la API")

	reserva, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	puerto := reserva.Addr().(*net.TCPAddr).Port
	require.NoError(t, reserva.Close())

	log, err := os.Create(filepath.Join(t.TempDir(), "api.log"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = log.Close() })

	cmd := exec.Command(binario)
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("API_PORT=%d", puerto),
		"API_ENV=test",
		"DATABASE_URL="+base,
		"AUTH_JWKS_URL=http://127.0.0.1:0/.well-known/jwks.json",
		"FRONTEND_URL=http://localhost:5140",
		"TZ=UTC",
	)
	cmd.Stdout, cmd.Stderr = log, log
	require.NoError(t, cmd.Start())

	var errorSalida error
	salio := make(chan struct{})
	go func() {
		errorSalida = cmd.Wait()
		close(salio)
	}()
	mostrarLog := func() {
		if t.Failed() {
			contenido, _ := os.ReadFile(log.Name())
			t.Logf("Salida de la API:\n%s", contenido)
		}
	}
	t.Cleanup(mostrarLog)
	t.Cleanup(func() {
		select {
		case <-salio:
			t.Errorf("la API terminó antes del cierre de la prueba: %v", errorSalida)
			return
		default:
		}
		// SIGTERM usa el cierre ordenado de cmd/api para volcar GOCOVERDIR.
		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
			t.Errorf("no se pudo cerrar la API: %v", err)
			_ = cmd.Process.Kill()
		}
		select {
		case <-salio:
			require.NoError(t, errorSalida, "la API debe terminar normalmente para escribir cobertura")
		case <-time.After(15 * time.Second):
			_ = cmd.Process.Kill()
			<-salio
			t.Error("la API no terminó tras SIGTERM")
		}
	})

	url := fmt.Sprintf("http://127.0.0.1:%d", puerto)
	httpCliente := &http.Client{Timeout: 2 * time.Second}
	t.Cleanup(httpCliente.CloseIdleConnections)

	limite := time.NewTimer(15 * time.Second)
	defer limite.Stop()
	reintento := time.NewTicker(50 * time.Millisecond)
	defer reintento.Stop()
	for {
		select {
		case <-salio:
			t.Fatalf("la API terminó durante el arranque: %v", errorSalida)
		case <-limite.C:
			t.Fatal("la API no quedó lista o no pudo conectar a PostgreSQL")
		case <-reintento.C:
			resp, err := httpCliente.Get(url + "/readyz")
			if err == nil {
				_ = resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					return &cliente{t: t, url: url, c: httpCliente}
				}
			}
		}
	}
}
