package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
)

// MF-06: el service recibe un contexto con plazo en cada operación.
type respuestasConPlazo struct {
	service.ServicioRespuestas
	restante time.Duration
}

func (s *respuestasConPlazo) Obtener(ctx context.Context, _ service.ObtenerRespuestaEntrada) (service.Respuesta, error) {
	if limite, ok := ctx.Deadline(); ok {
		s.restante = time.Until(limite)
	}
	return service.Respuesta{}, fmt.Errorf("consultar respuesta: %w", context.DeadlineExceeded)
}

func TestOperacionTienePlazoYResponde503AlVencer(t *testing.T) {
	svc := &respuestasConPlazo{}
	router := NewRouter(RouterDeps{Metrics: prometheus.NewRegistry(), Respuestas: svc})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/respuestas/30000000-0000-4000-8000-000000000001", nil))

	assert.Greater(t, svc.restante, time.Duration(0), "la operación debe llegar al service con plazo")
	assert.LessOrEqual(t, svc.restante, plazoOperacion)
	require.Equal(t, http.StatusServiceUnavailable, rec.Code)
	assert.Contains(t, rec.Header().Get("Content-Type"), tipoContenidoProblema)
	var problema struct{ Detail string }
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &problema))
	assert.Equal(t, mensajePlazoVencido, problema.Detail)
}

// MF-06: /readyz no queda esperando a una dependencia colgada.
func TestReadyzCortaUnaDependenciaColgada(t *testing.T) {
	router := NewRouter(RouterDeps{
		Metrics: prometheus.NewRegistry(),
		Readiness: []ReadinessCheck{{Name: "postgres", Check: func(ctx context.Context) error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(6 * time.Second):
				return errors.New("el chequeo no recibió la cancelación")
			}
		}}},
	})
	inicio := time.Now()
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
	assert.Less(t, time.Since(inicio), 4*time.Second)
}

// MF-28: las escrituras de respuestas rechazan cuerpos de más de 256 KiB.
func TestRespuestasRechazanCuerposGrandes(t *testing.T) {
	router := NewRouter(RouterDeps{Metrics: prometheus.NewRegistry()})
	const ruta = "/api/respuestas/30000000-0000-4000-8000-000000000001"
	cuerpo := `{"datos":{"x":"` + strings.Repeat("a", maxBytesRespuesta) + `"}}`
	for _, c := range []struct{ metodo, ruta string }{
		{http.MethodPost, "/api/respuestas"},
		{http.MethodPut, ruta},
		{http.MethodPost, ruta + "/enviar"},
	} {
		t.Run(c.metodo+" "+c.ruta, func(t *testing.T) {
			req := httptest.NewRequest(c.metodo, c.ruta, strings.NewReader(cuerpo))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Header().Get("Content-Type"), tipoContenidoProblema)
		})
	}
}
