package api

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MF-05: la documentación interactiva y el spec solo se publican fuera de prod.
func TestDocsSoloFueraDeProduccion(t *testing.T) {
	enDev := NewRouter(RouterDeps{Metrics: prometheus.NewRegistry(), PublicarDocs: true})
	enProd := NewRouter(RouterDeps{Metrics: prometheus.NewRegistry(), PublicarDocs: false})

	for _, ruta := range []string{"/api/docs", "/api/openapi.yaml"} {
		assert.Equal(t, http.StatusOK, do(enDev, ruta).Code, "en dev %s debe responder 200", ruta)
		assert.Equal(t, http.StatusNotFound, do(enProd, ruta).Code, "en prod %s debe responder 404", ruta)
	}
}

// MF-13: toda operación del contrato declara su permiso en x-permiso.
func TestCadaOperacionDeclaraSuPermiso(t *testing.T) {
	_, humaAPI := servidor(RouterDeps{})
	operaciones := 0
	for ruta, item := range humaAPI.OpenAPI().Paths {
		for metodo, op := range map[string]*huma.Operation{
			http.MethodGet: item.Get, http.MethodPost: item.Post, http.MethodPut: item.Put,
			http.MethodPatch: item.Patch, http.MethodDelete: item.Delete,
		} {
			if op == nil {
				continue
			}
			operaciones++
			permiso, _ := op.Extensions[extensionPermiso].(string)
			assert.Contains(t, []string{
				permisoPublico, permisoAutenticado, permisoFormulariosAdministrar, permisoRespuestasOperar,
			}, permiso, "%s %s no declara un %s válido", metodo, ruta, extensionPermiso)
			if metodo == http.MethodGet && (ruta == "/api/respuestas" || ruta == "/api/respuestas/{id}") {
				assert.Equal(t, permisoRespuestasOperar, permiso)
				assert.Equal(t, permisoRespuestasAdministrar, op.Extensions[extensionPermisoAlternativo])
			} else {
				assert.NotContains(t, op.Extensions, extensionPermisoAlternativo, "%s %s no admite un permiso alternativo", metodo, ruta)
			}
		}
	}
	require.Positive(t, operaciones)
}

// MF-42: se propaga un X-Request-Id válido y se reemplaza uno malicioso.
func TestRequestIDSePropagaOSeGenera(t *testing.T) {
	router := newTestRouter()

	pedir := func(id string) string {
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/healthz", nil)
		if id != "" {
			req.Header.Set(cabeceraRequestID, id)
		}
		router.ServeHTTP(rec, req)
		return rec.Header().Get(cabeceraRequestID)
	}

	assert.Equal(t, "abc-123", pedir("abc-123"))
	assert.Len(t, pedir(""), 32, "sin cabecera se genera un id")
	generado := pedir("con espacios\ny salto")
	assert.Len(t, generado, 32, "un id inválido se reemplaza")
	assert.NotContains(t, generado, "\n")
}

// MF-40: el log de cada petición trae los campos del DAS y nunca cabeceras sensibles ni cuerpos.
func TestLogDePeticionSinDatosSensibles(t *testing.T) {
	var salida bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&salida, nil)).With("servicio", "formularios", "version", "test")
	router := NewRouter(RouterDeps{Metrics: prometheus.NewRegistry(), Logger: logger})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/healthz?token=secreto-url",
		strings.NewReader(`{"rut":"11.111.111-1"}`))
	req.Header.Set("Authorization", "Bearer token-secreto")
	req.Header.Set("Cookie", "sesion=cookie-secreta")
	req.Header.Set(cabeceraRequestID, "req-1")
	router.ServeHTTP(httptest.NewRecorder(), req)

	var registro map[string]any
	require.NoError(t, json.Unmarshal(salida.Bytes(), &registro))
	for _, campo := range []string{"servicio", "version", "request_id", "metodo", "ruta", "estado", "duracion_ms"} {
		assert.Contains(t, registro, campo)
	}
	assert.Equal(t, "req-1", registro["request_id"])
	assert.Equal(t, "/healthz", registro["ruta"])
	for _, secreto := range []string{"token-secreto", "cookie-secreta", "11.111.111-1", "secreto-url"} {
		assert.NotContains(t, salida.String(), secreto)
	}
}
