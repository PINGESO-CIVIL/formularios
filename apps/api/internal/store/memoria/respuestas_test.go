package memoria_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/store/memoria"
)

func nuevoServicioRespuestasMemoria() *service.Respuestas {
	return service.NuevoServicioRespuestas(
		memoria.NuevoRepositorioRespuestas(),
		memoria.NuevoRepositorioFormularios(),
	)
}

func TestRepositorioMemoriaPrecargaDatosGenericosSinNombresDeProductos(t *testing.T) {
	ctx := context.Background()
	svc := nuevoServicioRespuestasMemoria()

	pagina, err := svc.Listar(ctx, service.FiltroRespuestas{})
	require.NoError(t, err)
	assert.Equal(t, 3, pagina.Total)
	assert.Len(t, pagina.Elementos, 3)

	crudo, err := json.Marshal(pagina.Elementos)
	require.NoError(t, err)
	contenido := strings.ToLower(string(crudo))

	prohibidos := []string{"inverfit", "mad360", "gatica", "skinlaser", "to usach"}
	for _, nombre := range prohibidos {
		assert.NotContains(t, contenido, nombre, "los datos simulados no deben mencionar productos reales")
	}

	assert.Contains(t, contenido, "calificacion")
	assert.Contains(t, contenido, "verificacion_visual")
	assert.Contains(t, contenido, "acepta_terminos")
}

func TestServicioRespuestasValidaYProtegeInmutabilidad(t *testing.T) {
	ctx := context.Background()
	svc := nuevoServicioRespuestasMemoria()

	// Enviar consentimiento con datos faltantes/inválidos devuelve ErrorValidacion por campo (RN-FOR-06).
	creada, err := svc.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: memoria.IDFormularioConsentimiento,
		VersionID:    memoria.IDVersionConsentimiento,
		SujetoTipo:   "participante",
		SujetoID:     "PA-0099",
		Datos:        map[string]any{"autoriza_contacto": false},
	})
	require.NoError(t, err)

	_, err = svc.Enviar(ctx, service.EnviarRespuestaEntrada{
		ID:    creada.ID,
		Datos: map[string]any{"acepta_terminos": false, "fecha_aceptacion": "2026-12-01"},
	})
	require.Error(t, err)

	var errVal *service.ErrorValidacion
	require.True(t, errors.As(err, &errVal))
	require.Len(t, errVal.Errores, 1)
	assert.Equal(t, "/datos/acepta_terminos", errVal.Errores[0].Puntero)

	// Una respuesta ya enviada no puede volver a editarse ni enviarse (RN-FOR-04).
	_, err = svc.GuardarBorrador(ctx, service.GuardarBorradorEntrada{
		ID:    memoria.IDRespuestaEncuesta,
		Datos: map[string]any{"calificacion": 1},
	})
	assert.ErrorIs(t, err, service.ErrConflictoEstado)

	_, err = svc.Enviar(ctx, service.EnviarRespuestaEntrada{ID: memoria.IDRespuestaEncuesta})
	assert.ErrorIs(t, err, service.ErrConflictoEstado)
}

func TestPropiedadYVisibilidadRespuestasPorActor(t *testing.T) {
	ctx := context.Background()
	svc := nuevoServicioRespuestasMemoria()

	const (
		actorA = "11111111-1111-4111-8111-111111111111"
		actorB = "22222222-2222-4222-8222-222222222222"
	)

	creadaA, err := svc.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: memoria.IDFormularioEncuesta,
		VersionID:    memoria.IDVersionEncuesta,
		Datos:        map[string]any{"calificacion": 5},
		ActorID:      actorA,
	})
	require.NoError(t, err)
	assert.Equal(t, actorA, creadaA.CreadoPor)

	// Actor B no puede leer, editar ni enviar la respuesta de actor A (RN-FOR-09 / MF-14).
	_, err = svc.Obtener(ctx, service.ObtenerRespuestaEntrada{ID: creadaA.ID, ActorID: actorB})
	assert.ErrorIs(t, err, service.ErrSinPermiso)

	_, err = svc.GuardarBorrador(ctx, service.GuardarBorradorEntrada{
		ID:      creadaA.ID,
		Datos:   map[string]any{"calificacion": 1},
		ActorID: actorB,
	})
	assert.ErrorIs(t, err, service.ErrSinPermiso)

	_, err = svc.Enviar(ctx, service.EnviarRespuestaEntrada{ID: creadaA.ID, ActorID: actorB})
	assert.ErrorIs(t, err, service.ErrSinPermiso)

	// Con EsAdministrador=true (respuestas:administrar) puede consultar y listar todas.
	vistaAdmin, err := svc.Obtener(ctx, service.ObtenerRespuestaEntrada{
		ID:              creadaA.ID,
		ActorID:         actorB,
		EsAdministrador: true,
	})
	require.NoError(t, err)
	assert.Equal(t, creadaA.ID, vistaAdmin.ID)

	propiasA, err := svc.Listar(ctx, service.FiltroRespuestas{ActorID: actorA})
	require.NoError(t, err)
	assert.Equal(t, 1, propiasA.Total)
	assert.Equal(t, creadaA.ID, propiasA.Elementos[0].ID)

	todasAdmin, err := svc.Listar(ctx, service.FiltroRespuestas{ActorID: actorB, EsAdministrador: true})
	require.NoError(t, err)
	assert.Equal(t, 4, todasAdmin.Total)
}
