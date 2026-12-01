package store_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/store"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/store/pruebapg"
)

// Pruebas del store de respuestas contra PostgreSQL real (issue #11, DAS §9).
// Requieren TEST_DATABASE_URL; sin ella se omiten.

func nuevosServiciosRespuestas(t *testing.T) (*service.Formularios, *service.Respuestas, *pgxpool.Pool) {
	t.Helper()
	pool := pruebapg.NuevaBase(t)
	repoForm := store.NuevoRepositorioFormularios(pool)
	repoResp := store.NuevoRepositorioRespuestas(pool)
	return service.NuevoServicioFormularios(repoForm), service.NuevoServicioRespuestas(repoResp, repoForm), pool
}

func esquemaRespuestaPG() map[string]any {
	return map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"rut":          map[string]any{"type": "string", "format": "rut"},
			"calificacion": map[string]any{"type": "integer", "minimum": 1, "maximum": 5},
			"comentario":   map[string]any{"type": "string", "maxLength": 200},
		},
		"required":             []any{"rut", "calificacion"},
		"additionalProperties": false,
	}
}

func prepararVersionPublicada(t *testing.T, svcForm *service.Formularios, respuestaUnica bool) (service.Formulario, service.Version) {
	t.Helper()
	ctx := contexto()
	f := crearFormulario(t, svcForm, service.CrearFormularioEntrada{
		Nombre:         "Formulario respuestas PG",
		Categoria:      "encuesta",
		RespuestaUnica: respuestaUnica,
	})
	v, err := svcForm.CrearVersion(ctx, service.CrearVersionEntrada{
		FormularioID: f.ID,
		Esquema:      esquemaRespuestaPG(),
		ActorID:      actorAdmin,
	})
	require.NoError(t, err)
	v, err = svcForm.PublicarVersion(ctx, f.ID, v.ID, actorAdmin)
	require.NoError(t, err)
	return f, v
}

// RN-FOR-04 a 09, MF-14, MF-24, MF-25, MF-26, MF-29: ciclo de vida real en PostgreSQL
// con validación parcial/completa, propiedad, filtros, inmutabilidad y auditoría.
func TestFlujoRespuestasPostgreSQL(t *testing.T) {
	svcForm, svcResp, pool := nuevosServiciosRespuestas(t)
	ctx := contexto()
	f, v := prepararVersionPublicada(t, svcForm, false)

	// Base nueva: ningún endpoint de respuestas tiene datos simulados.
	vacio, err := svcResp.Listar(ctx, service.FiltroRespuestas{EsAdministrador: true})
	require.NoError(t, err)
	assert.Zero(t, vacio.Total)

	// RN-FOR-05: versión en borrador se rechaza.
	vBorrador, err := svcForm.CrearVersion(ctx, service.CrearVersionEntrada{FormularioID: f.ID, ActorID: actorAdmin})
	require.NoError(t, err)
	_, err = svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID, VersionID: vBorrador.ID, ActorID: actorAdmin,
	})
	assert.ErrorIs(t, err, service.ErrVersionNoPublicada)

	// Iniciar en borrador (parcial, sin obligatorios).
	r1, err := svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID,
		VersionID:    v.ID,
		SujetoTipo:   "atencion",
		SujetoID:     "AT-100",
		Datos:        map[string]any{"comentario": "Inicio"},
		ActorID:      actorAdmin,
	})
	require.NoError(t, err)
	assert.Equal(t, service.EstadoBorrador, r1.Estado)
	assert.Equal(t, "AT-100", r1.SujetoID)

	// Guardar borrador parcial con RUT válido y sin calificación aún.
	r1, err = svcResp.GuardarBorrador(ctx, service.GuardarBorradorEntrada{
		ID:      r1.ID,
		Datos:   map[string]any{"rut": "12.345.678-5", "comentario": "Avance"},
		ActorID: actorAdmin,
	})
	require.NoError(t, err)
	assert.Equal(t, "12.345.678-5", r1.Datos["rut"])

	// RN-FOR-09: otro actor no puede ver ni modificar el borrador; admin sí puede consultar.
	_, err = svcResp.Obtener(ctx, service.ObtenerRespuestaEntrada{ID: r1.ID, ActorID: actorOtro})
	assert.ErrorIs(t, err, service.ErrSinPermiso)
	_, err = svcResp.GuardarBorrador(ctx, service.GuardarBorradorEntrada{
		ID: r1.ID, Datos: map[string]any{"comentario": "intruso"}, ActorID: actorOtro,
	})
	assert.ErrorIs(t, err, service.ErrSinPermiso)

	vistaAdmin, err := svcResp.Obtener(ctx, service.ObtenerRespuestaEntrada{
		ID: r1.ID, ActorID: actorOtro, EsAdministrador: true,
	})
	require.NoError(t, err)
	assert.Equal(t, r1.ID, vistaAdmin.ID)

	// RN-FOR-06: envío con faltante -> 422 sin cambiar estado en BD.
	_, err = svcResp.Enviar(ctx, service.EnviarRespuestaEntrada{ID: r1.ID, ActorID: actorAdmin})
	var errVal *service.ErrorValidacion
	require.ErrorAs(t, err, &errVal)
	assert.Equal(t, "/datos/calificacion", errVal.Errores[0].Puntero)

	// Envío completo válido.
	enviada, err := svcResp.Enviar(ctx, service.EnviarRespuestaEntrada{
		ID:      r1.ID,
		Datos:   map[string]any{"rut": "12.345.678-5", "calificacion": 5, "comentario": "Final"},
		ActorID: actorAdmin,
	})
	require.NoError(t, err)
	assert.Equal(t, service.EstadoEnviada, enviada.Estado)
	assert.NotEmpty(t, enviada.HashContenido)
	require.NotNil(t, enviada.EnviadaEn)

	// RN-FOR-04: inmutable tras enviar.
	_, err = svcResp.GuardarBorrador(ctx, service.GuardarBorradorEntrada{
		ID: r1.ID, Datos: map[string]any{"comentario": "cambio"}, ActorID: actorAdmin,
	})
	assert.ErrorIs(t, err, service.ErrConflictoEstado)
	_, err = svcResp.Enviar(ctx, service.EnviarRespuestaEntrada{ID: r1.ID, ActorID: actorAdmin})
	assert.ErrorIs(t, err, service.ErrConflictoEstado)

	// Listado filtrado por actor vs administrador.
	r2, err := svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID, VersionID: v.ID, SujetoTipo: "atencion", SujetoID: "AT-200", ActorID: actorOtro,
	})
	require.NoError(t, err)

	soloOtro, err := svcResp.Listar(ctx, service.FiltroRespuestas{ActorID: actorOtro})
	require.NoError(t, err)
	require.Equal(t, 1, soloOtro.Total)
	assert.Equal(t, r2.ID, soloOtro.Elementos[0].ID)

	todasEnviadas, err := svcResp.Listar(ctx, service.FiltroRespuestas{
		FormularioID: f.ID, Estado: service.EstadoEnviada, SujetoTipo: "atencion", SujetoID: "AT-100",
		EsAdministrador: true,
	})
	require.NoError(t, err)
	require.Equal(t, 1, todasEnviadas.Total)
	assert.Equal(t, r1.ID, todasEnviadas.Elementos[0].ID)

	// MF-29: exactamente 4 registros de auditoría sobre respuestas (crear r1, editar r1, enviar r1, crear r2).
	var accionesResp []string
	for _, reg := range leerAuditoria(t, pool) {
		if reg.Recurso == service.RecursoRespuesta {
			accionesResp = append(accionesResp, reg.Accion)
			assert.Equal(t, requestID, reg.RequestID)
		}
	}
	assert.Equal(t, []string{service.AccionCrear, service.AccionEditar, service.AccionEnviar, service.AccionCrear}, accionesResp)
}

// RN-FOR-07 / MF-27: 10 envíos concurrentes contra PostgreSQL real sobre el mismo borrador;
// exactamente 1 gana y deja 1 único registro de auditoría, los otros 9 reciben ErrConflictoEstado (409).
func TestEnviosConcurrentesPostgreSQL(t *testing.T) {
	svcForm, svcResp, pool := nuevosServiciosRespuestas(t)
	ctx := contexto()
	f, v := prepararVersionPublicada(t, svcForm, false)

	borrador, err := svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID,
		VersionID:    v.ID,
		Datos:        map[string]any{"rut": "12345678-5", "calificacion": 5},
		ActorID:      actorAdmin,
	})
	require.NoError(t, err)

	const intentos = 10
	var (
		listos, wg sync.WaitGroup
		mu         sync.Mutex
		exitos     int
		conflictos int
	)
	listos.Add(1)
	for range intentos {
		wg.Add(1)
		go func() {
			defer wg.Done()
			listos.Wait()
			_, err := svcResp.Enviar(ctx, service.EnviarRespuestaEntrada{
				ID:      borrador.ID,
				ActorID: actorAdmin,
			})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				exitos++
			case errors.Is(err, service.ErrConflictoEstado):
				conflictos++
			default:
				t.Errorf("error inesperado en envío concurrente: %v", err)
			}
		}()
	}
	listos.Done()
	wg.Wait()

	assert.Equal(t, 1, exitos)
	assert.Equal(t, intentos-1, conflictos)
	assert.Equal(t, 1, contar(t, pool,
		`SELECT count(*) FROM auditoria WHERE recurso = 'respuesta' AND accion = 'enviar' AND recurso_id = $1`,
		borrador.ID))
}

// RN-FOR-12 / MF-33: 10 inicios concurrentes en un formulario con respuesta_unica=true
// para el mismo usuario y sujeto dejan 1 sola respuesta y 9 ErrRespuestaUnicaDuplicada.
func TestRespuestaUnicaConcurrentePostgreSQL(t *testing.T) {
	svcForm, svcResp, pool := nuevosServiciosRespuestas(t)
	ctx := contexto()
	f, v := prepararVersionPublicada(t, svcForm, true)

	const intentos = 10
	var (
		listos, wg sync.WaitGroup
		mu         sync.Mutex
		exitos     int
		duplicados int
	)
	listos.Add(1)
	for range intentos {
		wg.Add(1)
		go func() {
			defer wg.Done()
			listos.Wait()
			_, err := svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
				FormularioID: f.ID, VersionID: v.ID,
				SujetoTipo: "practica", SujetoID: "PR-1", ActorID: actorAdmin,
			})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				exitos++
			case errors.Is(err, service.ErrRespuestaUnicaDuplicada):
				duplicados++
			default:
				t.Errorf("error inesperado en inicio concurrente: %v", err)
			}
		}()
	}
	listos.Done()
	wg.Wait()

	assert.Equal(t, 1, exitos)
	assert.Equal(t, intentos-1, duplicados)
	assert.Equal(t, 1, contar(t, pool, `SELECT count(*) FROM respuestas WHERE formulario_id = $1`, f.ID))
	assert.Equal(t, 1, contar(t, pool, `SELECT count(*) FROM auditoria WHERE recurso = 'respuesta' AND accion = 'crear'`))
}

// MF-29: si la auditoría falla dentro de la transacción de respuesta, el cambio se revierte completo.
func TestAuditoriaRespuestaEnMismaTransaccion(t *testing.T) {
	svcForm, svcResp, pool := nuevosServiciosRespuestas(t)
	ctx := contexto()
	f, v := prepararVersionPublicada(t, svcForm, false)

	_, err := pool.Exec(ctx, `
		CREATE OR REPLACE FUNCTION impedir_auditoria_respuestas() RETURNS trigger AS $$
		BEGIN
			IF NEW.recurso = 'respuesta' THEN
				RAISE EXCEPTION 'falla simulada de auditoría de respuestas';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql;
		CREATE TRIGGER bloquear_auditoria_respuestas
			BEFORE INSERT ON auditoria
			FOR EACH ROW EXECUTE FUNCTION impedir_auditoria_respuestas();
	`)
	require.NoError(t, err)

	_, err = svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID, VersionID: v.ID, ActorID: actorAdmin,
	})
	require.Error(t, err)
	assert.Zero(t, contar(t, pool, `SELECT count(*) FROM respuestas`), "el rollback debe revertir la inserción")
}

// MF-21: una versión con respuestas no puede borrarse físicamente (ON DELETE RESTRICT).
func TestSinBorradoFisicoConRespuestas(t *testing.T) {
	svcForm, svcResp, pool := nuevosServiciosRespuestas(t)
	ctx := contexto()
	f, v := prepararVersionPublicada(t, svcForm, false)

	_, err := svcResp.Iniciar(ctx, service.IniciarRespuestaEntrada{
		FormularioID: f.ID, VersionID: v.ID, ActorID: actorAdmin,
	})
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `DELETE FROM versiones_formulario WHERE id = $1`, v.ID)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23503", pgErr.Code)
}
