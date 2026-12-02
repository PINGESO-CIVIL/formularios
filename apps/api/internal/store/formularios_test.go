package store_test

import (
	"context"
	"errors"
	"sort"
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

// Pruebas del store de formularios contra PostgreSQL real (issue #9, DAS §9). Pasan por
// el service para ejercitar el flujo completo; requieren TEST_DATABASE_URL.

const (
	actorAdmin = "11111111-1111-4111-8111-111111111111"
	actorOtro  = "22222222-2222-4222-8222-222222222222"
	requestID  = "req-prueba-formularios"
)

func nuevoServicio(t *testing.T) (*service.Formularios, *pgxpool.Pool) {
	t.Helper()
	pool := pruebapg.NuevaBase(t)
	return service.NuevoServicioFormularios(store.NuevoRepositorioFormularios(pool)), pool
}

func contexto() context.Context {
	return service.ConRequestID(context.Background(), requestID)
}

func esquemaCon(campos ...string) map[string]any {
	propiedades := map[string]any{}
	for _, c := range campos {
		propiedades[c] = map[string]any{"type": "string", "maxLength": 100}
	}
	return map[string]any{
		"$schema":    "https://json-schema.org/draft/2020-12/schema",
		"type":       "object",
		"properties": propiedades,
	}
}

func crearFormulario(t *testing.T, svc *service.Formularios, e service.CrearFormularioEntrada) service.Formulario {
	t.Helper()
	if e.ActorID == "" {
		e.ActorID = actorAdmin
	}
	f, err := svc.CrearFormulario(contexto(), e)
	require.NoError(t, err)
	return f
}

type registroAuditoria struct {
	Actor, Accion, Recurso, RecursoID, RequestID string
}

func leerAuditoria(t *testing.T, pool *pgxpool.Pool) []registroAuditoria {
	t.Helper()
	filas, err := pool.Query(context.Background(),
		`SELECT actor_id::text, accion, recurso, recurso_id::text, coalesce(request_id, '')
		 FROM auditoria ORDER BY id`)
	require.NoError(t, err)
	defer filas.Close()
	var registros []registroAuditoria
	for filas.Next() {
		var r registroAuditoria
		require.NoError(t, filas.Scan(&r.Actor, &r.Accion, &r.Recurso, &r.RecursoID, &r.RequestID))
		registros = append(registros, r)
	}
	require.NoError(t, filas.Err())
	return registros
}

func contar(t *testing.T, pool *pgxpool.Pool, consulta string, args ...any) int {
	t.Helper()
	var n int
	require.NoError(t, pool.QueryRow(context.Background(), consulta, args...).Scan(&n))
	return n
}

// RN-FOR-01 a 03, MF-20, MF-22, MF-29: ciclo de vida completo con un rechazo por regla y
// un registro de auditoría por cada cambio exitoso.
func TestFlujoFormularioYVersiones(t *testing.T) {
	svc, pool := nuevoServicio(t)
	ctx := contexto()

	f := crearFormulario(t, svc, service.CrearFormularioEntrada{
		Codigo: "encuesta-clima", Nombre: " Encuesta de clima ", Categoria: "encuesta",
		Etiquetas: []string{"clima", "clima", " equipo "}, RespuestaUnica: true,
	})
	assert.Equal(t, "Encuesta de clima", f.Nombre)
	assert.Equal(t, []string{"clima", "equipo"}, f.Etiquetas)

	leido, err := svc.ObtenerFormulario(ctx, f.ID)
	require.NoError(t, err)
	assert.Equal(t, "encuesta-clima", leido.Codigo)
	assert.True(t, leido.RespuestaUnica)
	assert.Equal(t, service.EstadoFormularioActivo, leido.Estado)
	assert.Equal(t, actorAdmin, leido.CreadoPor)
	assert.Nil(t, leido.VersionVigente, "sin versiones publicadas no hay versión vigente")

	pagina, err := svc.ListarFormularios(ctx, service.FiltroFormularios{Codigo: "encuesta-clima"})
	require.NoError(t, err)
	require.Equal(t, 1, pagina.Total)
	assert.Equal(t, f.ID, pagina.Elementos[0].ID)

	v1, err := svc.CrearVersion(ctx, service.CrearVersionEntrada{
		FormularioID: f.ID, Esquema: esquemaCon("nombre"), ActorID: actorAdmin,
	})
	require.NoError(t, err)
	assert.Equal(t, 1, v1.Numero)
	assert.Equal(t, service.EstadoVersionBorrador, v1.Estado)

	_, err = svc.CrearVersion(ctx, service.CrearVersionEntrada{FormularioID: f.ID, ActorID: actorAdmin})
	require.ErrorIs(t, err, service.ErrBorradorExistente, "RN-FOR-02: un borrador por formulario")

	editada, err := svc.EditarVersion(ctx, service.EditarVersionEntrada{
		FormularioID: f.ID, VersionID: v1.ID, Esquema: esquemaCon("nombre", "correo"),
		EsquemaUI: map[string]any{"orden": []any{"nombre", "correo"}}, Notas: "Agrega correo.",
		ActorID: actorAdmin,
	})
	require.NoError(t, err)
	assert.Contains(t, editada.Esquema["properties"], "correo")
	assert.Equal(t, "Agrega correo.", editada.Notas)

	publicada, err := svc.PublicarVersion(ctx, f.ID, v1.ID, actorAdmin)
	require.NoError(t, err)
	assert.Equal(t, service.EstadoVersionPublicada, publicada.Estado)
	assert.Equal(t, actorAdmin, publicada.PublicadaPor)
	require.NotNil(t, publicada.PublicadaEn)

	_, err = svc.EditarVersion(ctx, service.EditarVersionEntrada{
		FormularioID: f.ID, VersionID: v1.ID, Esquema: esquemaCon("otro"), ActorID: actorAdmin,
	})
	require.ErrorIs(t, err, service.ErrVersionInmutable, "RN-FOR-01: una versión publicada no se edita")
	_, err = svc.PublicarVersion(ctx, f.ID, v1.ID, actorAdmin)
	require.ErrorIs(t, err, service.ErrVersionInmutable, "RN-FOR-01: no se publica dos veces")

	conVigente, err := svc.ObtenerFormulario(ctx, f.ID)
	require.NoError(t, err)
	require.NotNil(t, conVigente.VersionVigente)
	assert.Equal(t, v1.ID, conVigente.VersionVigente.ID)
	assert.Equal(t, 1, conVigente.VersionVigente.Numero)

	v2, err := svc.CrearVersion(ctx, service.CrearVersionEntrada{FormularioID: f.ID, ActorID: actorAdmin})
	require.NoError(t, err)
	assert.Equal(t, 2, v2.Numero, "RN-FOR-03: número correlativo")
	assert.Contains(t, v2.Esquema["properties"], "correo", "sin cuerpo copia la última versión")

	versiones, err := svc.ListarVersiones(ctx, service.FiltroVersiones{FormularioID: f.ID})
	require.NoError(t, err)
	require.Equal(t, 2, versiones.Total)
	assert.Equal(t, 2, versiones.Elementos[0].Numero, "la más nueva primero")
	soloPublicadas, err := svc.ListarVersiones(ctx, service.FiltroVersiones{
		FormularioID: f.ID, Estado: service.EstadoVersionPublicada,
	})
	require.NoError(t, err)
	assert.Equal(t, 1, soloPublicadas.Total)

	nombre, unica := "Encuesta de clima 2026", false
	actualizado, err := svc.ActualizarFormulario(ctx, service.ActualizarFormularioEntrada{
		ID: f.ID, Nombre: &nombre, RespuestaUnica: &unica, ActorID: actorOtro,
	})
	require.NoError(t, err)
	assert.Equal(t, nombre, actualizado.Nombre)
	assert.False(t, actualizado.RespuestaUnica)
	assert.Equal(t, "encuesta-clima", actualizado.Codigo, "el código no cambia")
	require.NotNil(t, actualizado.VersionVigente)

	archivado, err := svc.ArchivarFormulario(ctx, f.ID, actorAdmin)
	require.NoError(t, err)
	assert.Equal(t, service.EstadoFormularioArchivado, archivado.Estado)
	_, err = svc.ArchivarFormulario(ctx, f.ID, actorAdmin)
	require.NoError(t, err, "archivar es idempotente")

	_, err = svc.ActualizarFormulario(ctx, service.ActualizarFormularioEntrada{ID: f.ID, Nombre: &nombre})
	require.ErrorIs(t, err, service.ErrFormularioArchivado)
	_, err = svc.EditarVersion(ctx, service.EditarVersionEntrada{
		FormularioID: f.ID, VersionID: v2.ID, Esquema: esquemaCon("x"),
	})
	require.ErrorIs(t, err, service.ErrFormularioArchivado)

	_, err = svc.ObtenerFormulario(ctx, "99999999-0000-4000-8000-000000000000")
	require.ErrorIs(t, err, service.ErrFormularioNoEncontrado)
	_, err = svc.ObtenerVersion(ctx, f.ID, "99999999-0000-4000-8000-000000000000")
	require.ErrorIs(t, err, service.ErrVersionNoEncontrada)

	// MF-29: un registro por cambio exitoso, con actor y request_id; los rechazos y el
	// segundo archivado (sin cambios) no dejan registro.
	esperados := []registroAuditoria{
		{actorAdmin, service.AccionCrear, service.RecursoFormulario, f.ID, requestID},
		{actorAdmin, service.AccionCrear, service.RecursoVersion, v1.ID, requestID},
		{actorAdmin, service.AccionEditar, service.RecursoVersion, v1.ID, requestID},
		{actorAdmin, service.AccionPublicar, service.RecursoVersion, v1.ID, requestID},
		{actorAdmin, service.AccionCrear, service.RecursoVersion, v2.ID, requestID},
		{actorOtro, service.AccionActualizar, service.RecursoFormulario, f.ID, requestID},
		{actorAdmin, service.AccionArchivar, service.RecursoFormulario, f.ID, requestID},
	}
	assert.Equal(t, esperados, leerAuditoria(t, pool))
}

// El código es único y una operación rechazada no deja auditoría (MF-29).
func TestCodigoUnico(t *testing.T) {
	svc, pool := nuevoServicio(t)
	crearFormulario(t, svc, service.CrearFormularioEntrada{Codigo: "consentimiento", Nombre: "Uno"})

	_, err := svc.CrearFormulario(contexto(), service.CrearFormularioEntrada{
		Codigo: "consentimiento", Nombre: "Dos", ActorID: actorAdmin,
	})
	require.ErrorIs(t, err, service.ErrCodigoDuplicado)

	// Sin código no hay restricción: varios formularios pueden no tenerlo.
	crearFormulario(t, svc, service.CrearFormularioEntrada{Nombre: "Tres"})
	crearFormulario(t, svc, service.CrearFormularioEntrada{Nombre: "Cuatro"})

	assert.Equal(t, 3, contar(t, pool, "SELECT count(*) FROM formularios"))
	assert.Len(t, leerAuditoria(t, pool), 3)
}

// MF-29: si la auditoría no se puede escribir, el cambio tampoco queda.
func TestAuditoriaEnLaMismaTransaccion(t *testing.T) {
	pool := pruebapg.NuevaBase(t)
	repo := store.NuevoRepositorioFormularios(pool)
	svc := service.NuevoServicioFormularios(repo)
	f := crearFormulario(t, svc, service.CrearFormularioEntrada{Nombre: "Base"})

	invalida := service.Auditoria{ActorID: actorAdmin, Accion: "crear", Recurso: "formulario", RecursoID: "no-es-uuid"}
	nuevo := f
	nuevo.ID, nuevo.Nombre = "33333333-3333-4333-8333-333333333333", "No debe quedar"
	_, err := repo.CrearFormulario(context.Background(), nuevo, invalida)
	require.Error(t, err)

	cambiado := f
	cambiado.Nombre = "Tampoco debe quedar"
	_, err = repo.ActualizarFormulario(context.Background(), cambiado, invalida)
	require.Error(t, err)

	assert.Equal(t, 1, contar(t, pool, "SELECT count(*) FROM formularios"))
	actual, err := svc.ObtenerFormulario(context.Background(), f.ID)
	require.NoError(t, err)
	assert.Equal(t, "Base", actual.Nombre)
	assert.Len(t, leerAuditoria(t, pool), 1)
}

// MF-22, RN-FOR-02: de 20 creaciones simultáneas de borrador, solo una gana.
func TestBorradoresConcurrentes(t *testing.T) {
	svc, pool := nuevoServicio(t)
	f := crearFormulario(t, svc, service.CrearFormularioEntrada{Nombre: "Concurrente"})

	const intentos = 20
	errores := ejecutarEnParalelo(intentos, func() error {
		_, err := svc.CrearVersion(contexto(), service.CrearVersionEntrada{
			FormularioID: f.ID, Esquema: esquemaCon("campo"), ActorID: actorAdmin,
		})
		return err
	})

	exitos, rechazos := clasificar(t, errores, service.ErrBorradorExistente)
	assert.Equal(t, 1, exitos)
	assert.Equal(t, intentos-1, rechazos)
	assert.Equal(t, 1, contar(t, pool, "SELECT count(*) FROM versiones_formulario"))
	assert.Equal(t, 1, contar(t, pool, "SELECT count(*) FROM auditoria WHERE recurso = 'version'"))
}

// MF-20, RN-FOR-01: de 10 publicaciones simultáneas del mismo borrador, solo una gana.
func TestPublicacionesConcurrentes(t *testing.T) {
	svc, pool := nuevoServicio(t)
	f := crearFormulario(t, svc, service.CrearFormularioEntrada{Nombre: "Publicación"})
	v, err := svc.CrearVersion(contexto(), service.CrearVersionEntrada{
		FormularioID: f.ID, Esquema: esquemaCon("campo"), ActorID: actorAdmin,
	})
	require.NoError(t, err)

	const intentos = 10
	errores := ejecutarEnParalelo(intentos, func() error {
		_, err := svc.PublicarVersion(contexto(), f.ID, v.ID, actorAdmin)
		return err
	})

	exitos, rechazos := clasificar(t, errores, service.ErrVersionInmutable)
	assert.Equal(t, 1, exitos)
	assert.Equal(t, intentos-1, rechazos)
	assert.Equal(t, 1, contar(t, pool, "SELECT count(*) FROM auditoria WHERE accion = 'publicar'"))
}

// MF-23, RN-FOR-03: con creaciones y publicaciones en paralelo, los números quedan
// correlativos y sin repetidos.
func TestNumeracionCorrelativaConcurrente(t *testing.T) {
	svc, pool := nuevoServicio(t)
	f := crearFormulario(t, svc, service.CrearFormularioEntrada{Nombre: "Numeración"})

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 5 {
				v, err := svc.CrearVersion(contexto(), service.CrearVersionEntrada{
					FormularioID: f.ID, Esquema: esquemaCon("campo"), ActorID: actorAdmin,
				})
				if err != nil {
					continue // otro goroutine tiene el borrador abierto
				}
				_, _ = svc.PublicarVersion(contexto(), f.ID, v.ID, actorAdmin)
			}
		}()
	}
	wg.Wait()

	filas, err := pool.Query(context.Background(),
		"SELECT numero FROM versiones_formulario WHERE formulario_id = $1", f.ID)
	require.NoError(t, err)
	defer filas.Close()
	var numeros []int
	for filas.Next() {
		var n int
		require.NoError(t, filas.Scan(&n))
		numeros = append(numeros, n)
	}
	require.NoError(t, filas.Err())
	require.NotEmpty(t, numeros)
	sort.Ints(numeros)
	for i, n := range numeros {
		assert.Equal(t, i+1, n, "los números deben ser 1..N sin saltos ni repetidos")
	}
}

// RF-FOR-02: filtros, paginación y búsqueda literal (los comodines de ILIKE se escapan).
func TestListadoConFiltrosYBusquedaLiteral(t *testing.T) {
	svc, _ := nuevoServicio(t)
	crearFormulario(t, svc, service.CrearFormularioEntrada{Nombre: "Encuesta 100% anónima", Categoria: "encuesta"})
	crearFormulario(t, svc, service.CrearFormularioEntrada{Nombre: "Encuesta 1000", Categoria: "encuesta"})
	crearFormulario(t, svc, service.CrearFormularioEntrada{Nombre: "Checklist_diario", Categoria: "checklist"})
	ctx := contexto()

	casos := []struct {
		nombre string
		filtro service.FiltroFormularios
		total  int
	}{
		{"porcentaje literal", service.FiltroFormularios{Busqueda: "100%"}, 1},
		{"sin distinguir mayúsculas", service.FiltroFormularios{Busqueda: "ENCUESTA"}, 2},
		{"guion bajo literal", service.FiltroFormularios{Busqueda: "t_d"}, 1},
		{"categoría", service.FiltroFormularios{Categoria: "checklist"}, 1},
		{"estado archivado", service.FiltroFormularios{Estado: service.EstadoFormularioArchivado}, 0},
		{"sin filtros", service.FiltroFormularios{}, 3},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			pagina, err := svc.ListarFormularios(ctx, c.filtro)
			require.NoError(t, err)
			assert.Equal(t, c.total, pagina.Total)
			assert.Len(t, pagina.Elementos, c.total)
		})
	}

	pagina, err := svc.ListarFormularios(ctx, service.FiltroFormularios{Limite: 1, Desplazamiento: 1})
	require.NoError(t, err)
	assert.Equal(t, 3, pagina.Total)
	assert.Len(t, pagina.Elementos, 1)
}

// MF-21: nada con historial se borra físicamente (FKs ON DELETE RESTRICT).
func TestSinBorradoFisico(t *testing.T) {
	svc, pool := nuevoServicio(t)
	f := crearFormulario(t, svc, service.CrearFormularioEntrada{Nombre: "Con historial"})
	_, err := svc.CrearVersion(contexto(), service.CrearVersionEntrada{
		FormularioID: f.ID, Esquema: esquemaCon("campo"), ActorID: actorAdmin,
	})
	require.NoError(t, err)

	_, err = pool.Exec(context.Background(), "DELETE FROM formularios WHERE id = $1", f.ID)
	requireCodigoPg(t, err, "23503", "versiones_formulario_formulario_id_fkey")
}

// Migración 00002: respuestas.unica hace cumplir una respuesta por usuario y sujeto
// cuando el formulario lo pide, y no restringe a los formularios que aceptan varias.
func TestIndiceRespuestaUnicaPorSujeto(t *testing.T) {
	svc, pool := nuevoServicio(t)
	ctx := contexto()
	f := crearFormulario(t, svc, service.CrearFormularioEntrada{Nombre: "Consentimiento"})
	v, err := svc.CrearVersion(ctx, service.CrearVersionEntrada{
		FormularioID: f.ID, Esquema: esquemaCon("acepta"), ActorID: actorAdmin,
	})
	require.NoError(t, err)
	_, err = svc.PublicarVersion(ctx, f.ID, v.ID, actorAdmin)
	require.NoError(t, err)

	insertar := func(id, actor, sujeto string, unica bool) error {
		_, err := pool.Exec(context.Background(),
			`INSERT INTO respuestas (id, formulario_id, version_id, sujeto_tipo, sujeto_id, creado_por, unica)
			 VALUES ($1, $2, $3, 'actividad', $4, $5, $6)`, id, f.ID, v.ID, sujeto, actor, unica)
		return err
	}

	require.NoError(t, insertar("40000000-0000-4000-8000-000000000001", actorAdmin, "a-1", true))
	requireCodigoPg(t, insertar("40000000-0000-4000-8000-000000000002", actorAdmin, "a-1", true),
		"23505", "respuestas_unica_por_sujeto")
	require.NoError(t, insertar("40000000-0000-4000-8000-000000000003", actorAdmin, "a-2", true), "otro sujeto")
	require.NoError(t, insertar("40000000-0000-4000-8000-000000000004", actorOtro, "a-1", true), "otro usuario")
	require.NoError(t, insertar("40000000-0000-4000-8000-000000000005", actorAdmin, "a-1", false),
		"un formulario que acepta varias respuestas no se restringe")
	require.NoError(t, insertar("40000000-0000-4000-8000-000000000006", actorAdmin, "a-1", false))
}

func ejecutarEnParalelo(n int, fn func() error) []error {
	errores := make([]error, n)
	var listos, wg sync.WaitGroup
	listos.Add(1)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			listos.Wait() // todas parten a la vez
			errores[i] = fn()
		}()
	}
	listos.Done()
	wg.Wait()
	return errores
}

func clasificar(t *testing.T, errores []error, esperado error) (exitos, rechazos int) {
	t.Helper()
	for _, err := range errores {
		switch {
		case err == nil:
			exitos++
		case errors.Is(err, esperado):
			rechazos++
		default:
			t.Errorf("error inesperado: %v", err)
		}
	}
	return exitos, rechazos
}

func requireCodigoPg(t *testing.T, err error, codigo, restriccion string) {
	t.Helper()
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, codigo, pgErr.Code)
	assert.Equal(t, restriccion, pgErr.ConstraintName)
}
