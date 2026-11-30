package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
)

// servicioAuditoriaPrueba devuelve una página fija y guarda el último filtro recibido.
type servicioAuditoriaPrueba struct {
	ultimo service.FiltroAuditoria
}

func (s *servicioAuditoriaPrueba) Listar(_ context.Context, f service.FiltroAuditoria) (service.PaginaAuditoria, error) {
	s.ultimo = f
	return service.PaginaAuditoria{
		Elementos: []service.RegistroAuditoria{{
			ActorID: subSoloFormAdmin, Accion: service.AccionPublicar, Recurso: service.RecursoVersion,
			RecursoID: uuidVersionEncuesta, RequestID: "req-1",
			OcurridoEn: time.Date(2026, 11, 18, 10, 30, 0, 0, time.UTC),
		}},
		Total: 1, Limite: 5, Desplazamiento: 0,
	}, nil
}

// RF-FOR-13, DAS §6: GET /api/auditoria exige formularios:administrar, valida sus filtros
// en el contrato y no expone más que identificadores.
func TestConsultaAuditoria(t *testing.T) {
	svc := &servicioAuditoriaPrueba{}
	router := NewRouter(RouterDeps{
		Metrics:      prometheus.NewRegistry(),
		Autenticador: nuevoAutenticadorPrueba(),
		Auditoria:    svc,
	})

	casos := []struct {
		nombre, ruta, token string
		esperado            int
	}{
		{"sin token", "/api/auditoria", "", http.StatusUnauthorized},
		{"con respuestas:operar", "/api/auditoria", "tok-operador-a", http.StatusForbidden},
		{"con respuestas:administrar", "/api/auditoria", "tok-admin-resp", http.StatusForbidden},
		{"recurso_id no UUID", "/api/auditoria?recurso_id=123", "tok-form-admin", http.StatusUnprocessableEntity},
		{"recurso desconocido", "/api/auditoria?recurso=usuario", "tok-form-admin", http.StatusUnprocessableEntity},
		{"acción con caracteres inválidos", "/api/auditoria?accion=DROP%20TABLE", "tok-form-admin", http.StatusUnprocessableEntity},
		{"límite sobre el máximo", "/api/auditoria?limite=1000", "tok-form-admin", http.StatusUnprocessableEntity},
		{"con formularios:administrar", "/api/auditoria", "tok-form-admin", http.StatusOK},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			rec := hacerPeticionConCredencial(router, http.MethodGet, c.ruta, c.token, "", nil)
			assert.Equal(t, c.esperado, rec.Code, rec.Body.String())
			if c.esperado >= 400 {
				assert.Contains(t, rec.Header().Get("Content-Type"), tipoContenidoProblema)
			}
		})
	}

	ruta := "/api/auditoria?recurso=version&recurso_id=" + uuidVersionEncuesta +
		"&actor_id=" + subSoloFormAdmin + "&accion=publicar&limite=5&desplazamiento=10"
	rec := hacerPeticionConCredencial(router, http.MethodGet, ruta, "tok-form-admin", "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Equal(t, service.FiltroAuditoria{
		Recurso: "version", RecursoID: uuidVersionEncuesta, ActorID: subSoloFormAdmin,
		Accion: "publicar", Limite: 5, Desplazamiento: 10,
	}, svc.ultimo)

	var cuerpo struct {
		Elementos []map[string]any `json:"elementos"`
		Total     int              `json:"total"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &cuerpo))
	require.Len(t, cuerpo.Elementos, 1)
	assert.Equal(t, 1, cuerpo.Total)
	assert.Equal(t, map[string]any{
		"actor_id": subSoloFormAdmin, "accion": "publicar", "recurso": "version",
		"recurso_id": uuidVersionEncuesta, "request_id": "req-1", "ocurrido_en": "2026-11-18T10:30:00Z",
	}, cuerpo.Elementos[0], "solo identificadores, sin el id interno ni contenido")
}
