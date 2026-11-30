package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/store"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/store/pruebapg"
)

// RF-FOR-13: la consulta de auditoría filtra, pagina y ordena lo más reciente primero,
// contra PostgreSQL real. Los registros los escriben los cambios de formularios.
func TestConsultaAuditoria(t *testing.T) {
	pool := pruebapg.NuevaBase(t)
	formularios := service.NuevoServicioFormularios(store.NuevoRepositorioFormularios(pool))
	auditoria := service.NuevoServicioAuditoria(store.NuevoRepositorioAuditoria(pool))

	ctxA := service.ConRequestID(context.Background(), "req-a")
	ctxB := service.ConRequestID(context.Background(), "req-b")
	f, err := formularios.CrearFormulario(ctxA, service.CrearFormularioEntrada{Nombre: "Uno", ActorID: actorAdmin})
	require.NoError(t, err)
	v, err := formularios.CrearVersion(ctxA, service.CrearVersionEntrada{
		FormularioID: f.ID, Esquema: esquemaCon("campo"), ActorID: actorAdmin,
	})
	require.NoError(t, err)
	_, err = formularios.PublicarVersion(ctxB, f.ID, v.ID, actorOtro)
	require.NoError(t, err)
	otro, err := formularios.CrearFormulario(ctxB, service.CrearFormularioEntrada{Nombre: "Dos", ActorID: actorOtro})
	require.NoError(t, err)

	todo, err := auditoria.Listar(context.Background(), service.FiltroAuditoria{})
	require.NoError(t, err)
	require.Equal(t, 4, todo.Total)
	assert.Equal(t, 20, todo.Limite, "límite por defecto")
	acciones := make([]string, 0, len(todo.Elementos))
	for _, r := range todo.Elementos {
		acciones = append(acciones, r.Accion+" "+r.Recurso)
		assert.False(t, r.OcurridoEn.IsZero())
	}
	assert.Equal(t, []string{"crear formulario", "publicar version", "crear version", "crear formulario"},
		acciones, "lo más reciente primero")
	assert.Equal(t, service.RegistroAuditoria{
		ActorID: actorOtro, Accion: service.AccionPublicar, Recurso: service.RecursoVersion,
		RecursoID: v.ID, RequestID: "req-b", OcurridoEn: todo.Elementos[1].OcurridoEn,
	}, todo.Elementos[1])

	casos := []struct {
		nombre string
		filtro service.FiltroAuditoria
		total  int
	}{
		{"por recurso", service.FiltroAuditoria{Recurso: service.RecursoFormulario}, 2},
		{"por recurso_id", service.FiltroAuditoria{RecursoID: v.ID}, 2},
		{"por actor", service.FiltroAuditoria{ActorID: actorOtro}, 2},
		{"por acción", service.FiltroAuditoria{Accion: service.AccionPublicar}, 1},
		{"combinados", service.FiltroAuditoria{Recurso: service.RecursoFormulario, ActorID: actorOtro}, 1},
		{"sin coincidencias", service.FiltroAuditoria{RecursoID: "99999999-0000-4000-8000-000000000000"}, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			pagina, err := auditoria.Listar(context.Background(), c.filtro)
			require.NoError(t, err)
			assert.Equal(t, c.total, pagina.Total)
			assert.Len(t, pagina.Elementos, c.total)
		})
	}

	pagina, err := auditoria.Listar(context.Background(), service.FiltroAuditoria{Limite: 1, Desplazamiento: 3})
	require.NoError(t, err)
	assert.Equal(t, 4, pagina.Total)
	require.Len(t, pagina.Elementos, 1)
	assert.Equal(t, f.ID, pagina.Elementos[0].RecursoID, "la página 4 de 1 es el primer cambio")

	soloOtro, err := auditoria.Listar(context.Background(), service.FiltroAuditoria{RecursoID: otro.ID})
	require.NoError(t, err)
	require.Equal(t, 1, soloOtro.Total)
	assert.Equal(t, "req-b", soloOtro.Elementos[0].RequestID)
}
