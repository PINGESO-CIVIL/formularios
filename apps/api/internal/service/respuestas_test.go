package service_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/store/memoria"
)

const (
	subActorA = "11111111-1111-4111-8111-111111111111"
	subActorB = "22222222-2222-4222-8222-222222222222"
	subAdmin  = "33333333-3333-4333-8333-333333333333"
)

func esquemaConRUTyObligatorios() map[string]any {
	return map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"nombre":       map[string]any{"type": "string", "minLength": 2, "maxLength": 100},
			"rut":          map[string]any{"type": "string", "format": "rut"},
			"calificacion": map[string]any{"type": "integer", "minimum": 1, "maximum": 5},
			"comentario":   map[string]any{"type": "string", "maxLength": 200},
		},
		"required":             []any{"nombre", "rut", "calificacion"},
		"additionalProperties": false,
	}
}

func nuevoEntornoRespuestas(t *testing.T, respuestaUnica bool) (
	*service.Formularios,
	*service.Respuestas,
	*memoria.RepositorioRespuestas,
	service.Formulario,
	service.Version,
) {
	t.Helper()
	ctx := service.ConRequestID(context.Background(), "req-test-respuestas")
	repoForm := memoria.NuevoRepositorioFormularios()
	repoResp := memoria.NuevoRepositorioRespuestas()
	svcForm := service.NuevoServicioFormularios(repoForm)
	svcResp := service.NuevoServicioRespuestas(repoResp, repoForm)

	f, err := svcForm.CrearFormulario(ctx, service.CrearFormularioEntrada{
		Nombre:         "Ficha de prueba",
		Categoria:      "ficha",
		RespuestaUnica: respuestaUnica,
		ActorID:        subAdmin,
	})
	require.NoError(t, err)

	v, err := svcForm.CrearVersion(ctx, service.CrearVersionEntrada{
		FormularioID: f.ID,
		Esquema:      esquemaConRUTyObligatorios(),
		ActorID:      subAdmin,
	})
	require.NoError(t, err)

	v, err = svcForm.PublicarVersion(ctx, f.ID, v.ID, subAdmin)
	require.NoError(t, err)
	return svcForm, svcResp, repoResp, f, v
}

// RN-FOR-05 / MF-24: solo se puede responder sobre una versión publicada de un formulario activo.
func TestRespuestasRechazaVersionBorradorYFormularioArchivado(t *testing.T) {
	ctx := context.Background()
	svcForm, svcResp, _, f, vPub := nuevoEntornoRespuestas(t, false)

	// Versión en borrador -> 409 (ErrVersionNoPublicada).
	vBorrador, err := svcForm.CrearVersion(ctx, service.CrearVersionEntrada{
		FormularioID: f.ID,
		ActorID:      subAdmin,
	})
	require.NoError(t, err)

	_, err = svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID,
		VersionID:    vBorrador.ID,
		ActorID:      subActorA,
	})
	assert.ErrorIs(t, err, service.ErrVersionNoPublicada)

	// Formulario o versión inexistente -> 404.
	_, err = svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: "00000000-0000-4000-8000-000000000099",
		VersionID:    vPub.ID,
		ActorID:      subActorA,
	})
	assert.ErrorIs(t, err, service.ErrFormularioNoEncontrado)

	_, err = svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID,
		VersionID:    "00000000-0000-4000-8000-000000000098",
		ActorID:      subActorA,
	})
	assert.ErrorIs(t, err, service.ErrVersionNoEncontrada)

	// Se inicia borrador sobre versión publicada y luego se archiva el formulario.
	borrador, err := svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID,
		VersionID:    vPub.ID,
		ActorID:      subActorA,
	})
	require.NoError(t, err)

	_, err = svcForm.ArchivarFormulario(ctx, f.ID, subAdmin)
	require.NoError(t, err)

	// Tras archivar no se puede iniciar, editar borrador ni enviar -> ErrVersionNoPublicada (409).
	_, err = svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID,
		VersionID:    vPub.ID,
		ActorID:      subActorA,
	})
	assert.ErrorIs(t, err, service.ErrVersionNoPublicada)

	_, err = svcResp.GuardarBorrador(ctx, service.GuardarBorradorEntrada{
		ID:      borrador.ID,
		Datos:   map[string]any{"comentario": "tarde"},
		ActorID: subActorA,
	})
	assert.ErrorIs(t, err, service.ErrVersionNoPublicada)

	_, err = svcResp.Enviar(ctx, service.EnviarRespuestaEntrada{
		ID: borrador.ID,
		Datos: map[string]any{
			"nombre": "Ana", "rut": "12345678-5", "calificacion": 5,
		},
		ActorID: subActorA,
	})
	assert.ErrorIs(t, err, service.ErrVersionNoPublicada)
}

// RN-FOR-04, RN-FOR-06, RN-FOR-09, MF-14, MF-25, MF-26: borrador parcial, envío completo con RUT,
// autoría estricta, lectura con respuestas:administrar, inmutabilidad y auditoría.
func TestCicloVidaRealRespuestasYReglasDeNegocio(t *testing.T) {
	ctx := service.ConRequestID(context.Background(), "req-ciclo-resp")
	_, svcResp, repoResp, f, v := nuevoEntornoRespuestas(t, false)

	// Iniciar con tipo inválido en datos iniciales -> 422 en validación parcial.
	_, err := svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID,
		VersionID:    v.ID,
		Datos:        map[string]any{"calificacion": "cinco"},
		ActorID:      subActorA,
	})
	var errVal *service.ErrorValidacion
	require.ErrorAs(t, err, &errVal)
	assert.Equal(t, "/datos/calificacion", errVal.Errores[0].Puntero)

	// Iniciar vacío sin obligatorios -> éxito (modo parcial).
	creada, err := svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID,
		VersionID:    v.ID,
		SujetoTipo:   "ficha",
		SujetoID:     "F-001",
		ActorID:      subActorA,
	})
	require.NoError(t, err)
	assert.Equal(t, service.EstadoBorrador, creada.Estado)
	assert.Equal(t, subActorA, creada.CreadoPor)
	assert.Nil(t, creada.EnviadaEn)
	assert.Empty(t, creada.HashContenido)

	// Guardar borrador parcial: permite omitir obligatorios, pero rechaza RUT con DV inválido.
	_, err = svcResp.GuardarBorrador(ctx, service.GuardarBorradorEntrada{
		ID:      creada.ID,
		Datos:   map[string]any{"rut": "12345678-0"},
		ActorID: subActorA,
	})
	require.ErrorAs(t, err, &errVal)
	assert.Equal(t, "/datos/rut", errVal.Errores[0].Puntero)

	guardada, err := svcResp.GuardarBorrador(ctx, service.GuardarBorradorEntrada{
		ID:      creada.ID,
		Datos:   map[string]any{"comentario": "Avance parcial", "rut": "12.345.678-5"},
		ActorID: subActorA,
	})
	require.NoError(t, err)
	assert.Equal(t, "Avance parcial", guardada.Datos["comentario"])

	// RN-FOR-09: otro usuario no puede leer, editar ni enviar el borrador de subActorA.
	_, err = svcResp.Obtener(ctx, service.ObtenerRespuestaEntrada{ID: creada.ID, ActorID: subActorB})
	assert.ErrorIs(t, err, service.ErrSinPermiso)
	_, err = svcResp.GuardarBorrador(ctx, service.GuardarBorradorEntrada{
		ID: creada.ID, Datos: map[string]any{"comentario": "ajeno"}, ActorID: subActorB,
	})
	assert.ErrorIs(t, err, service.ErrSinPermiso)
	_, err = svcResp.Enviar(ctx, service.EnviarRespuestaEntrada{ID: creada.ID, ActorID: subActorB})
	assert.ErrorIs(t, err, service.ErrSinPermiso)

	// respuestas:administrar sí puede consultar y listar todas.
	leidaAdmin, err := svcResp.Obtener(ctx, service.ObtenerRespuestaEntrada{
		ID: creada.ID, ActorID: subAdmin, EsAdministrador: true,
	})
	require.NoError(t, err)
	assert.Equal(t, creada.ID, leidaAdmin.ID)

	// RN-FOR-06: envío incompleto rechaza campos obligatorios faltantes.
	_, err = svcResp.Enviar(ctx, service.EnviarRespuestaEntrada{
		ID:      creada.ID,
		ActorID: subActorA,
	})
	require.ErrorAs(t, err, &errVal)
	punteros := make([]string, 0, len(errVal.Errores))
	for _, e := range errVal.Errores {
		punteros = append(punteros, e.Puntero)
		assert.Nil(t, e.Valor, "no debe repetir valores enviados en errores de respuesta")
	}
	assert.ElementsMatch(t, []string{"/datos/nombre", "/datos/calificacion"}, punteros)

	// Envío completo válido fija estado enviada, hash_contenido y enviada_en.
	enviada, err := svcResp.Enviar(ctx, service.EnviarRespuestaEntrada{
		ID: creada.ID,
		Datos: map[string]any{
			"nombre": "Ana Pérez", "rut": "12.345.678-5", "calificacion": 5, "comentario": "OK",
		},
		ActorID: subActorA,
	})
	require.NoError(t, err)
	assert.Equal(t, service.EstadoEnviada, enviada.Estado)
	assert.NotEmpty(t, enviada.HashContenido)
	require.NotNil(t, enviada.EnviadaEn)

	// RN-FOR-04 y RN-FOR-07: inmutable tras envío.
	_, err = svcResp.GuardarBorrador(ctx, service.GuardarBorradorEntrada{
		ID: creada.ID, Datos: map[string]any{"comentario": "editado"}, ActorID: subActorA,
	})
	assert.ErrorIs(t, err, service.ErrConflictoEstado)
	_, err = svcResp.Enviar(ctx, service.EnviarRespuestaEntrada{ID: creada.ID, ActorID: subActorA})
	assert.ErrorIs(t, err, service.ErrConflictoEstado)

	// Auditoría: exactamente 3 acciones exitosas (crear, editar, enviar) con request_id.
	aud := repoResp.Auditoria()
	require.Len(t, aud, 3)
	assert.Equal(t, []string{service.AccionCrear, service.AccionEditar, service.AccionEnviar},
		[]string{aud[0].Accion, aud[1].Accion, aud[2].Accion})
	for _, a := range aud {
		assert.Equal(t, service.RecursoRespuesta, a.Recurso)
		assert.Equal(t, creada.ID, a.RecursoID)
		assert.Equal(t, subActorA, a.ActorID)
		assert.Equal(t, "req-ciclo-resp", a.RequestID)
	}
}

// RN-FOR-07 / MF-27: envíos concurrentes sobre el mismo borrador; solo uno gana y el resto recibe 409.
func TestEnvioConcurrenteSoloUnoGana(t *testing.T) {
	ctx := context.Background()
	_, svcResp, repoResp, f, v := nuevoEntornoRespuestas(t, false)

	creada, err := svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID,
		VersionID:    v.ID,
		Datos: map[string]any{
			"nombre": "Ana Pérez", "rut": "12345678-5", "calificacion": 4,
		},
		ActorID: subActorA,
	})
	require.NoError(t, err)

	const intentos = 10
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		exitos   int
		rechazos int
	)
	for range intentos {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svcResp.Enviar(ctx, service.EnviarRespuestaEntrada{
				ID:      creada.ID,
				ActorID: subActorA,
			})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				exitos++
			case errors.Is(err, service.ErrConflictoEstado):
				rechazos++
			default:
				t.Errorf("error inesperado: %v", err)
			}
		}()
	}
	wg.Wait()

	assert.Equal(t, 1, exitos)
	assert.Equal(t, intentos-1, rechazos)
	// 1 crear + 1 enviar en auditoría.
	assert.Len(t, repoResp.Auditoria(), 2)
}

// RN-FOR-12 / MF-33: con respuesta_unica=true solo se admite una respuesta por usuario y sujeto.
func TestRespuestaUnicaPorSujeto(t *testing.T) {
	ctx := context.Background()
	_, svcResp, _, f, v := nuevoEntornoRespuestas(t, true)

	_, err := svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID, VersionID: v.ID, SujetoTipo: "atencion", SujetoID: "AT-1", ActorID: subActorA,
	})
	require.NoError(t, err)

	// Mismo usuario y sujeto -> 409 (ErrRespuestaUnicaDuplicada).
	_, err = svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID, VersionID: v.ID, SujetoTipo: "atencion", SujetoID: "AT-1", ActorID: subActorA,
	})
	assert.ErrorIs(t, err, service.ErrRespuestaUnicaDuplicada)

	// Otro sujeto u otro usuario -> permitido.
	_, err = svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID, VersionID: v.ID, SujetoTipo: "atencion", SujetoID: "AT-2", ActorID: subActorA,
	})
	require.NoError(t, err)

	_, err = svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID, VersionID: v.ID, SujetoTipo: "atencion", SujetoID: "AT-1", ActorID: subActorB,
	})
	require.NoError(t, err)
}
