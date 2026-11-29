package api

import (
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MF-12/MF-13: cada operación de formularios y versiones declara el permiso acordado en
// docs/requerimientos.md. Si alguien cambia un permiso, esta prueba lo hace explícito.
func TestPermisosDeFormulariosYVersiones(t *testing.T) {
	_, humaAPI := servidor(RouterDeps{})
	esperados := map[string]string{
		"crearFormulario":      permisoFormulariosAdministrar,
		"listarFormularios":    permisoAutenticado,
		"obtenerFormulario":    permisoAutenticado,
		"actualizarFormulario": permisoFormulariosAdministrar,
		"archivarFormulario":   permisoFormulariosAdministrar,
		"crearVersion":         permisoFormulariosAdministrar,
		"listarVersiones":      permisoAutenticado,
		"obtenerVersion":       permisoAutenticado,
		"editarVersion":        permisoFormulariosAdministrar,
		"publicarVersion":      permisoFormulariosAdministrar,
	}
	encontrados := map[string]string{}
	for _, item := range humaAPI.OpenAPI().Paths {
		for _, op := range operacionesDe(item.Get, item.Post, item.Put, item.Patch, item.Delete) {
			if _, interesa := esperados[op.OperationID]; interesa {
				encontrados[op.OperationID], _ = op.Extensions[extensionPermiso].(string)
			}
		}
	}
	assert.Equal(t, esperados, encontrados)
}

// Sin servicio inyectado (como al generar el contrato) los endpoints responden 503 y no
// entran en pánico.
func TestSinServicioRespondeNoDisponible(t *testing.T) {
	router := newTestRouter()
	rec := do(router, "/api/formularios")
	require.Equal(t, http.StatusServiceUnavailable, rec.Code)
	assert.Contains(t, rec.Header().Get("Content-Type"), "application/problem+json")
}

// operacionesDe descarta los métodos que la ruta no define.
func operacionesDe(ops ...*huma.Operation) []*huma.Operation {
	var definidas []*huma.Operation
	for _, op := range ops {
		if op != nil {
			definidas = append(definidas, op)
		}
	}
	return definidas
}
