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

func nuevoServicio() *service.Formularios {
	return service.NuevoServicioFormularios(memoria.NuevoRepositorioFormularios())
}

func esquemaValido() map[string]any {
	return map[string]any{
		"type":       "object",
		"properties": map[string]any{"nombre": map[string]any{"type": "string"}},
	}
}

func crearFormulario(t *testing.T, s *service.Formularios) service.Formulario {
	t.Helper()
	f, err := s.CrearFormulario(context.Background(), service.CrearFormularioEntrada{Nombre: "  Inspección  "})
	require.NoError(t, err)
	return f
}

func TestCrearFormularioQuedaActivoSinVersionVigente(t *testing.T) {
	f := crearFormulario(t, nuevoServicio())

	assert.Equal(t, "Inspección", f.Nombre)
	assert.Equal(t, service.EstadoFormularioActivo, f.Estado)
	assert.Equal(t, service.ActorSimuladoDefecto, f.CreadoPor)
	assert.Nil(t, f.VersionVigente)
	assert.Equal(t, []string{}, f.Etiquetas)
}

func TestEtiquetasSeNormalizanYSeLimitan(t *testing.T) {
	s := nuevoServicio()
	f, err := s.CrearFormulario(context.Background(), service.CrearFormularioEntrada{
		Nombre: "x", Etiquetas: []string{" a ", "a", "", "b"},
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"a", "b"}, f.Etiquetas)

	_, err = s.CrearFormulario(context.Background(), service.CrearFormularioEntrada{
		Nombre: "x", Etiquetas: []string{"una-etiqueta-con-muchisimos-mas-de-cuarenta-caracteres"},
	})
	var errVal *service.ErrorValidacion
	require.ErrorAs(t, err, &errVal)
	assert.Equal(t, "/etiquetas/0", errVal.Errores[0].Puntero)
}

// Flujo completo de versiones: borrador → publicada → nuevo borrador que copia la anterior.
func TestCicloDeVidaDeVersiones(t *testing.T) {
	ctx := context.Background()
	s := nuevoServicio()
	f := crearFormulario(t, s)

	v1, err := s.CrearVersion(ctx, service.CrearVersionEntrada{FormularioID: f.ID})
	require.NoError(t, err)
	assert.Equal(t, 1, v1.Numero)
	assert.Equal(t, service.EstadoVersionBorrador, v1.Estado)
	assert.Equal(t, "object", v1.Esquema["type"], "sin versiones previas parte de un objeto vacío")

	v1, err = s.EditarVersion(ctx, service.EditarVersionEntrada{
		FormularioID: f.ID, VersionID: v1.ID, Esquema: esquemaValido(), Notas: "primera",
	})
	require.NoError(t, err)

	v1, err = s.PublicarVersion(ctx, f.ID, v1.ID, "")
	require.NoError(t, err)
	assert.Equal(t, service.EstadoVersionPublicada, v1.Estado)
	require.NotNil(t, v1.PublicadaEn)
	assert.Equal(t, service.ActorSimuladoDefecto, v1.PublicadaPor)

	conVigente, err := s.ObtenerFormulario(ctx, f.ID)
	require.NoError(t, err)
	require.NotNil(t, conVigente.VersionVigente)
	assert.Equal(t, v1.ID, conVigente.VersionVigente.ID)

	v2, err := s.CrearVersion(ctx, service.CrearVersionEntrada{FormularioID: f.ID})
	require.NoError(t, err)
	assert.Equal(t, 2, v2.Numero, "RN-FOR-03: número correlativo")
	assert.Equal(t, esquemaValido()["properties"], v2.Esquema["properties"], "copia el esquema de la última versión")
	assert.Equal(t, "primera", v2.Notas)

	pagina, err := s.ListarVersiones(ctx, service.FiltroVersiones{FormularioID: f.ID})
	require.NoError(t, err)
	assert.Equal(t, 2, pagina.Total)
	assert.Equal(t, 2, pagina.Elementos[0].Numero, "la más nueva primero")
}

// RN-FOR-01: una versión publicada no se edita ni se vuelve a publicar.
func TestVersionPublicadaEsInmutable(t *testing.T) {
	ctx := context.Background()
	s := nuevoServicio()

	_, err := s.EditarVersion(ctx, service.EditarVersionEntrada{
		FormularioID: memoria.IDFormularioEncuesta, VersionID: memoria.IDVersionEncuesta, Esquema: esquemaValido(),
	})
	assert.ErrorIs(t, err, service.ErrVersionInmutable)

	_, err = s.PublicarVersion(ctx, memoria.IDFormularioEncuesta, memoria.IDVersionEncuesta, "")
	assert.ErrorIs(t, err, service.ErrVersionInmutable)

	v, err := s.ObtenerVersion(ctx, memoria.IDFormularioEncuesta, memoria.IDVersionEncuesta)
	require.NoError(t, err)
	assert.NotContains(t, v.Esquema["properties"], "nombre", "el esquema publicado no cambió")
}

// RN-FOR-02: un formulario tiene como máximo un borrador.
func TestSegundoBorradorSeRechaza(t *testing.T) {
	_, err := nuevoServicio().CrearVersion(context.Background(),
		service.CrearVersionEntrada{FormularioID: memoria.IDFormularioEncuesta})
	assert.ErrorIs(t, err, service.ErrBorradorExistente)
}

// RN-FOR-02 y RN-FOR-03 con concurrencia: de muchos intentos simultáneos solo uno crea
// el borrador y ningún número se repite.
func TestBorradoresConcurrentesSoloUnoGana(t *testing.T) {
	ctx := context.Background()
	s := nuevoServicio()
	f := crearFormulario(t, s)

	const intentos = 20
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
			_, err := s.CrearVersion(ctx, service.CrearVersionEntrada{FormularioID: f.ID})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				exitos++
			case errors.Is(err, service.ErrBorradorExistente), errors.Is(err, service.ErrNumeroVersionDuplicado):
				rechazos++
			default:
				t.Errorf("error inesperado: %v", err)
			}
		}()
	}
	wg.Wait()

	assert.Equal(t, 1, exitos)
	assert.Equal(t, intentos-1, rechazos)
	pagina, err := s.ListarVersiones(ctx, service.FiltroVersiones{FormularioID: f.ID})
	require.NoError(t, err)
	assert.Equal(t, 1, pagina.Total)
}

func TestFormularioArchivadoNoAdmiteCambios(t *testing.T) {
	ctx := context.Background()
	s := nuevoServicio()
	f := crearFormulario(t, s)

	archivado, err := s.ArchivarFormulario(ctx, f.ID, "")
	require.NoError(t, err)
	assert.Equal(t, service.EstadoFormularioArchivado, archivado.Estado)

	otraVez, err := s.ArchivarFormulario(ctx, f.ID, "")
	require.NoError(t, err, "archivar es idempotente")
	assert.Equal(t, archivado.ActualizadoEn, otraVez.ActualizadoEn)

	_, err = s.CrearVersion(ctx, service.CrearVersionEntrada{FormularioID: f.ID})
	assert.ErrorIs(t, err, service.ErrFormularioArchivado)

	nombre := "otro"
	_, err = s.ActualizarFormulario(ctx, service.ActualizarFormularioEntrada{ID: f.ID, Nombre: &nombre})
	assert.ErrorIs(t, err, service.ErrFormularioArchivado)
}

func TestEsquemaInvalidoSeRechazaPorCampo(t *testing.T) {
	ctx := context.Background()
	s := nuevoServicio()

	_, err := s.EditarVersion(ctx, service.EditarVersionEntrada{
		FormularioID: memoria.IDFormularioEncuesta, VersionID: memoria.IDBorradorEncuesta,
		Esquema: map[string]any{"type": "array", "properties": "no-es-objeto"},
	})
	var errVal *service.ErrorValidacion
	require.ErrorAs(t, err, &errVal)
	punteros := []string{errVal.Errores[0].Puntero, errVal.Errores[1].Puntero}
	assert.ElementsMatch(t, []string{"/esquema/type", "/esquema/properties"}, punteros)

	t.Run("rechaza $ref externo (RN-FOR-08, MF-28)", func(t *testing.T) {
		_, err := s.EditarVersion(ctx, service.EditarVersionEntrada{
			FormularioID: memoria.IDFormularioEncuesta, VersionID: memoria.IDBorradorEncuesta,
			Esquema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"externo": map[string]any{"$ref": "https://externo.ejemplo/esquema.json"},
				},
			},
		})
		var ev *service.ErrorValidacion
		require.ErrorAs(t, err, &ev)
		require.NotEmpty(t, ev.Errores)
		assert.Equal(t, "/esquema/properties/externo/$ref", ev.Errores[0].Puntero)
	})

	t.Run("rechaza meta-esquema 2020-12 inválido", func(t *testing.T) {
		_, err := s.EditarVersion(ctx, service.EditarVersionEntrada{
			FormularioID: memoria.IDFormularioEncuesta, VersionID: memoria.IDBorradorEncuesta,
			Esquema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"edad": map[string]any{"type": "integer", "minimum": "texto"},
				},
			},
		})
		var ev *service.ErrorValidacion
		require.ErrorAs(t, err, &ev)
		require.NotEmpty(t, ev.Errores)
		assert.Equal(t, "/esquema/properties/edad/minimum", ev.Errores[0].Puntero)
	})
}

func TestVersionDeOtroFormularioNoSeEncuentra(t *testing.T) {
	_, err := nuevoServicio().ObtenerVersion(context.Background(),
		memoria.IDFormularioChecklist, memoria.IDVersionEncuesta)
	assert.ErrorIs(t, err, service.ErrVersionNoEncontrada)
}

func TestListarFormulariosFiltraYPagina(t *testing.T) {
	ctx := context.Background()
	s := nuevoServicio()

	archivados, err := s.ListarFormularios(ctx, service.FiltroFormularios{Estado: service.EstadoFormularioArchivado})
	require.NoError(t, err)
	require.Equal(t, 1, archivados.Total)
	assert.Equal(t, memoria.IDFormularioArchivado, archivados.Elementos[0].ID)

	porNombre, err := s.ListarFormularios(ctx, service.FiltroFormularios{Busqueda: "ENCUESTA"})
	require.NoError(t, err)
	assert.Equal(t, 1, porNombre.Total)

	pagina, err := s.ListarFormularios(ctx, service.FiltroFormularios{Limite: 2, Desplazamiento: 3})
	require.NoError(t, err)
	assert.Equal(t, 4, pagina.Total)
	assert.Len(t, pagina.Elementos, 1)

	vacia, err := s.ListarFormularios(ctx, service.FiltroFormularios{Desplazamiento: 50})
	require.NoError(t, err)
	assert.Empty(t, vacia.Elementos)
	assert.Equal(t, 20, vacia.Limite, "límite por defecto")
}

// El store devuelve copias: modificar lo recibido no altera lo guardado.
func TestLasLecturasNoExponenElEstadoInterno(t *testing.T) {
	ctx := context.Background()
	s := nuevoServicio()

	v, err := s.ObtenerVersion(ctx, memoria.IDFormularioEncuesta, memoria.IDVersionEncuesta)
	require.NoError(t, err)
	v.Esquema["type"] = "alterado"

	otra, err := s.ObtenerVersion(ctx, memoria.IDFormularioEncuesta, memoria.IDVersionEncuesta)
	require.NoError(t, err)
	assert.Equal(t, "object", otra.Esquema["type"])
}
