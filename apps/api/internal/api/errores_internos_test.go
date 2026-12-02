package api

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
)

// urlConClave arma en tiempo de ejecución una URL con credenciales falsas, para que
// ningún escáner de secretos la vea escrita en el código.
func urlConClave(esquema, usuario, clave, resto string) string {
	return esquema + "://" + usuario + ":" + clave + "@" + resto
}

// errorInternoEnvenenado trae todo lo que nunca debe llegar al cliente: SQL, código
// SQLSTATE, una ruta del servidor y una URL de conexión con clave.
var errorInternoEnvenenado = errors.New(`listar auditoría: pq: relation "auditoria" does not exist ` +
	`(SQLSTATE 42P01) at /src/apps/api/internal/store/auditoria.go:33 ` +
	urlConClave("postgres", "formularios", "clave-secreta-e2e", "postgres:5432/formularios"))

var fragmentosInternos = []string{"pq:", "SQLSTATE", "42P01", "auditoria.go", "/src/apps/api", "clave-secreta-e2e", "postgres://"}

type servicioAuditoriaQueFalla struct{}

func (servicioAuditoriaQueFalla) Listar(context.Context, service.FiltroAuditoria) (service.PaginaAuditoria, error) {
	return service.PaginaAuditoria{}, errorInternoEnvenenado
}

// capturarLog redirige el logger por defecto a un buffer durante la prueba.
func capturarLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })
	return &buf
}

// MF-41, DAS §6: un error interno responde 500 en RFC 9457 con un mensaje genérico, sin
// SQL, trazas, rutas ni datos de conexión; la causa queda en el log con su request_id.
func TestErrorInternoNoExponeDetalles(t *testing.T) {
	logs := capturarLog(t)
	router := NewRouter(RouterDeps{
		Metrics:      prometheus.NewRegistry(),
		Autenticador: nuevoAutenticadorPrueba(),
		Auditoria:    servicioAuditoriaQueFalla{},
	})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/auditoria", nil)
	req.Header.Set("Authorization", "Bearer tok-form-admin")
	req.Header.Set("X-Request-Id", "req-error-interno")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Contains(t, rec.Header().Get("Content-Type"), tipoContenidoProblema)
	assert.Contains(t, rec.Body.String(), mensajeErrorInterno)
	assert.NotContains(t, rec.Body.String(), `"errors"`, "un 500 no lleva detalles de la causa")
	for _, fragmento := range fragmentosInternos {
		assert.NotContains(t, rec.Body.String(), fragmento, "la respuesta no debe exponer %q", fragmento)
	}

	assert.Contains(t, logs.String(), `"level":"ERROR"`)
	assert.Contains(t, logs.String(), `"request_id":"req-error-interno"`)
	assert.Contains(t, logs.String(), "SQLSTATE 42P01", "la causa queda en el log para diagnosticar")
	assert.Contains(t, logs.String(), "postgres://***:***@postgres:5432")
	assert.NotContains(t, logs.String(), "clave-secreta-e2e", "el log nunca guarda contraseñas")
}

// Los 4xx conservan sus detalles (los 422 por campo son para quien envió la petición) y
// un 503 conserva su mensaje; solo se ocultan las causas de los 5xx.
func TestErrorSinDetallesInternosPorEstado(t *testing.T) {
	logs := capturarLog(t)

	conDetalle := errorSinDetallesInternos(nil, http.StatusUnprocessableEntity, "entrada inválida",
		&huma.ErrorDetail{Message: "Debe ser texto.", Location: "body.nombre"})
	modelo, ok := conDetalle.(*huma.ErrorModel)
	require.True(t, ok)
	require.Len(t, modelo.Errors, 1)
	assert.Equal(t, "body.nombre", modelo.Errors[0].Location)

	noDisponible := errorSinDetallesInternos(nil, http.StatusServiceUnavailable,
		"El servicio de identidad no está disponible temporalmente.")
	assert.Equal(t, http.StatusServiceUnavailable, noDisponible.GetStatus())
	assert.Equal(t, "El servicio de identidad no está disponible temporalmente.", noDisponible.Error())

	interno := errorSinDetallesInternos(nil, http.StatusInternalServerError, "unexpected error occurred", errorInternoEnvenenado)
	modelo, ok = interno.(*huma.ErrorModel)
	require.True(t, ok)
	assert.Equal(t, mensajeErrorInterno, modelo.Detail)
	assert.Empty(t, modelo.Errors)
	assert.Contains(t, logs.String(), "SQLSTATE 42P01", "la causa se registra solo en el log del servidor")
	assert.NotContains(t, logs.String(), "clave-secreta-e2e")
}

func TestSinCredenciales(t *testing.T) {
	casos := map[string]string{
		urlConClave("postgres", "formularios", "clave", "postgres:5432/db"):                                     "postgres://***:***@postgres:5432/db",
		"error en " + urlConClave("https", "u", "p", "x.cl/a") + " y en " + urlConClave("redis", "a", "b", "h"): "error en https://***:***@x.cl/a y en redis://***:***@h",
		"sin credenciales: https://x.cl/a?b=c":                                                                  "sin credenciales: https://x.cl/a?b=c",
		"pq: relation \"auditoria\" does not exist":                                                             "pq: relation \"auditoria\" does not exist",
	}
	for entrada, esperado := range casos {
		assert.Equal(t, esperado, sinCredenciales(entrada), entrada)
	}
}
