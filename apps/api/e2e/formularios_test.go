package e2e

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	api "github.com/PINGESO-CIVIL/formularios/apps/api/internal/api"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/pruebajwt"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/store/memoria"
)

// cliente envuelve el servidor HTTP usado por cada escenario.
type cliente struct {
	t     *testing.T
	url   string
	c     *http.Client
	token string
}

const actorE2E = "e9bfeb73-45d0-45fe-9528-0a0f1959d855"

func nuevoCliente(t *testing.T) *cliente {
	t.Helper()
	emisor := pruebajwt.Nuevo(t, "e2e-local")
	jwks := httptest.NewServer(emisor)
	t.Cleanup(jwks.Close)
	token := emisor.Firmar(t, pruebajwt.Claims(actorE2E, "formularios:administrar"))
	if binario := os.Getenv("API_E2E_BINARIO"); binario != "" {
		return iniciarBinario(t, binario, jwks.URL, token)
	}
	srv := httptest.NewServer(api.NewRouter(api.RouterDeps{
		Metrics:      prometheus.NewRegistry(),
		Autenticador: api.NuevoAutenticadorJWKS(jwks.URL),
		Formularios:  service.NuevoServicioFormularios(memoria.NuevoRepositorioFormularios()),
	}))
	t.Cleanup(srv.Close)
	return &cliente{t: t, url: srv.URL, c: srv.Client(), token: token}
}

// pedir envía cuerpo (string JSON o nil) y devuelve estado, Content-Type y el JSON decodificado.
func (c *cliente) pedir(metodo, ruta string, cuerpo any) (int, string, map[string]any) {
	c.t.Helper()
	var lector io.Reader
	switch v := cuerpo.(type) {
	case nil:
	case string:
		lector = strings.NewReader(v)
	case []byte:
		lector = bytes.NewReader(v)
	}
	req, err := http.NewRequestWithContext(c.t.Context(), metodo, c.url+ruta, lector)
	require.NoError(c.t, err)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if lector != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.c.Do(req)
	require.NoError(c.t, err)
	defer resp.Body.Close()
	crudo, err := io.ReadAll(resp.Body)
	require.NoError(c.t, err)
	var decodificado map[string]any
	if len(crudo) > 0 {
		require.NoError(c.t, json.Unmarshal(crudo, &decodificado), "cuerpo no JSON: %s", crudo)
	}
	return resp.StatusCode, resp.Header.Get("Content-Type"), decodificado
}

func TestFlujoCompletoDeFormularioYVersiones(t *testing.T) {
	c := nuevoCliente(t)

	// RF-FOR-01: crear formulario.
	estado, _, f := c.pedir(http.MethodPost, "/api/formularios",
		`{"nombre":"Inspección de bodega","categoria":"checklist","etiquetas":["bodega"]}`)
	require.Equal(t, http.StatusCreated, estado, f)
	assert.Equal(t, "activo", f["estado"])
	assert.Equal(t, actorE2E, f["creado_por"])
	assert.NotContains(t, f, "version_vigente", "sin versiones publicadas no hay vigente")
	base := "/api/formularios/" + f["id"].(string)

	// RF-FOR-04: borrador sin cuerpo parte de un objeto vacío.
	estado, _, v1 := c.pedir(http.MethodPost, base+"/versiones", nil)
	require.Equal(t, http.StatusCreated, estado, v1)
	assert.EqualValues(t, 1, v1["numero"])
	assert.Equal(t, "borrador", v1["estado"])
	ruta1 := base + "/versiones/" + v1["id"].(string)

	// RN-FOR-02: segundo borrador → 409 en problem+json.
	estado, tipo, problema := c.pedir(http.MethodPost, base+"/versiones", `{}`)
	assert.Equal(t, http.StatusConflict, estado)
	assert.Contains(t, tipo, "application/problem+json")
	assert.Contains(t, problema["detail"], "borrador")

	// RN-FOR-08 (Hito 1): esquema cuya raíz no es objeto → 422 por campo.
	estado, _, problema = c.pedir(http.MethodPut, ruta1, `{"esquema":{"type":"array"}}`)
	require.Equal(t, http.StatusUnprocessableEntity, estado, problema)
	errores := problema["errors"].([]any)
	assert.Equal(t, "/esquema/type", errores[0].(map[string]any)["location"])

	// Editar con un esquema válido.
	esquema := `{"esquema":{"type":"object","properties":{"ok":{"type":"boolean"}}},` +
		`"esquema_ui":{"orden":["ok"]},"notas":"primera"}`
	estado, _, v1 = c.pedir(http.MethodPut, ruta1, esquema)
	require.Equal(t, http.StatusOK, estado, v1)
	assert.Equal(t, "primera", v1["notas"])

	// RF-FOR-05: publicar.
	estado, _, v1 = c.pedir(http.MethodPost, ruta1+"/publicar", nil)
	require.Equal(t, http.StatusOK, estado, v1)
	assert.Equal(t, "publicada", v1["estado"])
	assert.NotEmpty(t, v1["publicada_en"])
	assert.NotEmpty(t, v1["publicada_por"])

	// RN-FOR-01: la publicada no se edita ni se republica.
	estado, _, _ = c.pedir(http.MethodPut, ruta1, esquema)
	assert.Equal(t, http.StatusConflict, estado)
	estado, _, _ = c.pedir(http.MethodPost, ruta1+"/publicar", nil)
	assert.Equal(t, http.StatusConflict, estado)

	// RF-FOR-02: el formulario muestra su versión vigente.
	estado, _, f = c.pedir(http.MethodGet, base, nil)
	require.Equal(t, http.StatusOK, estado)
	vigente := f["version_vigente"].(map[string]any)
	assert.Equal(t, v1["id"], vigente["id"])

	// RN-FOR-03: el siguiente borrador es el número 2 y copia el esquema.
	estado, _, v2 := c.pedir(http.MethodPost, base+"/versiones", nil)
	require.Equal(t, http.StatusCreated, estado, v2)
	assert.EqualValues(t, 2, v2["numero"])
	assert.Equal(t, v1["esquema"], v2["esquema"])

	// RF-FOR-06: listar versiones, la más nueva primero, y filtrar por estado.
	estado, _, lista := c.pedir(http.MethodGet, base+"/versiones", nil)
	require.Equal(t, http.StatusOK, estado)
	assert.EqualValues(t, 2, lista["total"])
	assert.EqualValues(t, 2, lista["elementos"].([]any)[0].(map[string]any)["numero"])
	_, _, lista = c.pedir(http.MethodGet, base+"/versiones?estado=publicada", nil)
	assert.EqualValues(t, 1, lista["total"])

	// RF-FOR-03: actualizar metadatos y archivar.
	estado, _, f = c.pedir(http.MethodPatch, base, `{"nombre":"Inspección de bodega 2026"}`)
	require.Equal(t, http.StatusOK, estado, f)
	assert.Equal(t, "Inspección de bodega 2026", f["nombre"])
	assert.Equal(t, "checklist", f["categoria"], "los campos no enviados no cambian")

	estado, _, f = c.pedir(http.MethodPost, base+"/archivar", nil)
	require.Equal(t, http.StatusOK, estado)
	assert.Equal(t, "archivado", f["estado"])
	estado, _, _ = c.pedir(http.MethodPatch, base, `{"nombre":"no"}`)
	assert.Equal(t, http.StatusConflict, estado)
	estado, _, _ = c.pedir(http.MethodPut, base+"/versiones/"+v2["id"].(string), esquema)
	assert.Equal(t, http.StatusConflict, estado, "un archivado no admite cambios en sus borradores")
}

func TestDatosSimuladosCoherentesConRespuestas(t *testing.T) {
	if os.Getenv("API_E2E_BINARIO") != "" {
		// El binario real guarda los formularios en PostgreSQL (issue #9): ya no hay
		// catálogo simulado que comparar. Esta prueba se elimina cuando las respuestas
		// también sean reales (issue #11).
		t.Skip("solo aplica a los datos simulados en memoria")
	}
	c := nuevoCliente(t)

	estado, _, lista := c.pedir(http.MethodGet, "/api/formularios?estado=activo", nil)
	require.Equal(t, http.StatusOK, estado)
	assert.EqualValues(t, 3, lista["total"])

	// La versión 1 de la encuesta es la que usan las respuestas simuladas.
	estado, _, v := c.pedir(http.MethodGet,
		"/api/formularios/"+memoria.IDFormularioEncuesta+"/versiones/"+memoria.IDVersionEncuesta, nil)
	require.Equal(t, http.StatusOK, estado)
	assert.Equal(t, "publicada", v["estado"])
	assert.Contains(t, v["esquema"].(map[string]any)["properties"], "calificacion")
}

func TestErroresDeContrato(t *testing.T) {
	c := nuevoCliente(t)
	// Formulario archivado propio de la prueba: funciona con datos en memoria y con
	// PostgreSQL, sin depender de un id simulado.
	estado, _, archivado := c.pedir(http.MethodPost, "/api/formularios", `{"nombre":"Archivado para la prueba"}`)
	require.Equal(t, http.StatusCreated, estado)
	idArchivado := archivado["id"].(string)
	estado, _, _ = c.pedir(http.MethodPost, "/api/formularios/"+idArchivado+"/archivar", nil)
	require.Equal(t, http.StatusOK, estado)
	casos := []struct {
		nombre, metodo, ruta string
		cuerpo               any
		estado               int
	}{
		{"formulario inexistente", http.MethodGet, "/api/formularios/10000000-0000-4000-8000-0000000000ff", nil, http.StatusNotFound},
		{"versión de otro formulario", http.MethodGet,
			"/api/formularios/" + memoria.IDFormularioChecklist + "/versiones/" + memoria.IDVersionEncuesta, nil, http.StatusNotFound},
		{"id que no es uuid", http.MethodGet, "/api/formularios/no-es-uuid", nil, http.StatusUnprocessableEntity},
		{"nombre vacío", http.MethodPost, "/api/formularios", `{"nombre":""}`, http.StatusUnprocessableEntity},
		{"sin nombre", http.MethodPost, "/api/formularios", `{}`, http.StatusUnprocessableEntity},
		{"campo desconocido", http.MethodPost, "/api/formularios", `{"nombre":"x","tenant_id":"y"}`, http.StatusUnprocessableEntity},
		{"límite fuera de rango", http.MethodGet, "/api/formularios?limite=500", nil, http.StatusUnprocessableEntity},
		{"estado desconocido", http.MethodGet, "/api/formularios?estado=borrado", nil, http.StatusUnprocessableEntity},
		{"editar sin esquema", http.MethodPut,
			"/api/formularios/" + memoria.IDFormularioEncuesta + "/versiones/" + memoria.IDBorradorEncuesta, `{"notas":"x"}`, http.StatusUnprocessableEntity},
		{"esquema enorme", http.MethodPut,
			"/api/formularios/" + memoria.IDFormularioEncuesta + "/versiones/" + memoria.IDBorradorEncuesta,
			[]byte(`{"esquema":{"type":"object","description":"` + strings.Repeat("x", 300*1024) + `"}}`), http.StatusRequestEntityTooLarge},
		{"archivado no admite versiones", http.MethodPost, "/api/formularios/" + idArchivado + "/versiones", nil, http.StatusConflict},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			c.t = t
			estado, tipo, cuerpo := c.pedir(caso.metodo, caso.ruta, caso.cuerpo)
			assert.Equal(t, caso.estado, estado, cuerpo)
			assert.Contains(t, tipo, "application/problem+json")
		})
	}
}

// TestValidacionEsquemas202012 verifica RN-FOR-08 y MF-28 contra la API HTTP real
// (tanto en memoria como en el binario compilado contra PostgreSQL).
func TestValidacionEsquemas202012(t *testing.T) {
	c := nuevoCliente(t)

	estado, _, f := c.pedir(http.MethodPost, "/api/formularios", `{"nombre":"Validación 2020-12"}`)
	require.Equal(t, http.StatusCreated, estado, f)
	rutaVersiones := "/api/formularios/" + f["id"].(string) + "/versiones"

	estado, _, v := c.pedir(http.MethodPost, rutaVersiones, nil)
	require.Equal(t, http.StatusCreated, estado, v)
	rutaBorrador := rutaVersiones + "/" + v["id"].(string)

	// Esquema profundo (> 16 niveles).
	profundo := map[string]any{"type": "string"}
	for range 16 {
		profundo = map[string]any{"type": "object", "properties": map[string]any{"n": profundo}}
	}
	cuerpoProfundo, err := json.Marshal(map[string]any{"esquema": profundo})
	require.NoError(t, err)

	rechazos := []struct {
		nombre  string
		cuerpo  any
		puntero string
	}{
		{
			nombre:  "ref remoto https",
			cuerpo:  `{"esquema":{"type":"object","properties":{"a":{"$ref":"https://externo.ejemplo/a.json"}}}}`,
			puntero: "/esquema/properties/a/$ref",
		},
		{
			nombre:  "id externo",
			cuerpo:  `{"esquema":{"$id":"https://externo.ejemplo/base.json","type":"object"}}`,
			puntero: "/esquema/$id",
		},
		{
			nombre:  "draft distinto de 2020-12",
			cuerpo:  `{"esquema":{"$schema":"http://json-schema.org/draft-07/schema#","type":"object"}}`,
			puntero: "/esquema/$schema",
		},
		{
			nombre:  "meta-esquema inválido",
			cuerpo:  `{"esquema":{"type":"object","properties":{"edad":{"type":"integer","minimum":"no-numero"}}}}`,
			puntero: "/esquema/properties/edad/minimum",
		},
		{
			nombre:  "regex inválida",
			cuerpo:  `{"esquema":{"type":"object","properties":{"cod":{"type":"string","pattern":"[roto"}}}}`,
			puntero: "/esquema",
		},
		{
			nombre:  "ref local inexistente",
			cuerpo:  `{"esquema":{"type":"object","properties":{"x":{"$ref":"#/$defs/no_existe"}}}}`,
			puntero: "/esquema",
		},
		{
			nombre:  "profundidad excesiva",
			cuerpo:  cuerpoProfundo,
			puntero: "/esquema/",
		},
	}

	for _, caso := range rechazos {
		t.Run(caso.nombre, func(t *testing.T) {
			sub := *c
			sub.t = t
			estado, tipo, problema := sub.pedir(http.MethodPut, rutaBorrador, caso.cuerpo)
			require.Equal(t, http.StatusUnprocessableEntity, estado, problema)
			assert.Contains(t, tipo, "application/problem+json")
			errores, ok := problema["errors"].([]any)
			require.True(t, ok)
			require.NotEmpty(t, errores)
			ubicacion := errores[0].(map[string]any)["location"].(string)
			assert.True(t, strings.HasPrefix(ubicacion, caso.puntero), "ubicacion=%s esperada=%s", ubicacion, caso.puntero)
		})
	}

	// Esquema 2020-12 válido con $defs, $ref local, if/then y formato rut.
	esquemaValido := `{
		"esquema": {
			"$schema": "https://json-schema.org/draft/2020-12/schema",
			"type": "object",
			"$defs": {"rut_cl": {"type": "string", "format": "rut"}},
			"properties": {
				"rut": {"$ref": "#/$defs/rut_cl"},
				"contacto": {"type": "boolean"},
				"correo": {"type": "string", "format": "email"}
			},
			"required": ["rut"],
			"if": {"required": ["contacto"], "properties": {"contacto": {"const": true}}},
			"then": {"required": ["correo"]}
		}
	}`
	estado, _, editada := c.pedir(http.MethodPut, rutaBorrador, esquemaValido)
	require.Equal(t, http.StatusOK, estado, editada)
	estado, _, publicada := c.pedir(http.MethodPost, rutaBorrador+"/publicar", nil)
	require.Equal(t, http.StatusOK, estado, publicada)
	assert.Equal(t, "publicada", publicada["estado"])
}
