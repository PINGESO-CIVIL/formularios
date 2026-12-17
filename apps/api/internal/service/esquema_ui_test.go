package service_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/store/memoria"
)

// Validación estructural y de límites de esquema_ui (issue #10, RN-FOR-08, MF-28).

func TestValidarEsquemaUIAceptaCasosValidos(t *testing.T) {
	casos := map[string]map[string]any{
		"nil":   nil,
		"vacío": {},
		"orden y campos completos con visible_si": {
			"orden": []any{"calificacion", "recomendaria", "correo_contacto"},
			"campos": map[string]any{
				"calificacion": map[string]any{
					"widget":   "escala",
					"etiqueta": "¿Cómo evalúa la atención?",
					"ayuda":    "De 1 a 5.",
					"marcador": "5",
				},
				"correo_contacto": map[string]any{
					"widget":     "texto",
					"visible_si": map[string]any{"campo": "recomendaria", "igual": false},
				},
			},
		},
		"secciones con descripción y claves extensibles": {
			"secciones": []any{
				map[string]any{
					"titulo":      "Evaluación",
					"descripcion": "Bloque principal",
					"campos":      []any{"calificacion", "comentario"},
				},
			},
			"widgets": map[string]any{"comentario": "area_texto"},
		},
	}

	for nombre, ui := range casos {
		t.Run(nombre, func(t *testing.T) {
			require.NoError(t, service.ValidarEsquemaUI(ui))
		})
	}
}

func TestValidarEsquemaUIRechazaEstructuraYLimites(t *testing.T) {
	profundo := map[string]any{"hoja": "x"}
	for range 9 {
		profundo = map[string]any{"nivel": profundo}
	}

	muchosNodos := map[string]any{}
	listaGrande := make([]any, 2005)
	for i := range listaGrande {
		listaGrande[i] = fmt.Sprintf("campo_%d", i)
	}
	muchosNodos["orden"] = listaGrande

	casos := []struct {
		nombre   string
		ui       map[string]any
		puntero  string
		contiene string
	}{
		{
			nombre:   "anidación excesiva",
			ui:       map[string]any{"extra": profundo},
			puntero:  "/esquema_ui",
			contiene: "niveles de anidación",
		},
		{
			nombre:   "cantidad excesiva de elementos",
			ui:       muchosNodos,
			puntero:  "/esquema_ui",
			contiene: "demasiado grande",
		},
		{
			nombre:   "orden no es lista",
			ui:       map[string]any{"orden": "calificacion"},
			puntero:  "/esquema_ui/orden",
			contiene: "lista de nombres",
		},
		{
			nombre:   "orden contiene elemento no texto o vacío",
			ui:       map[string]any{"orden": []any{"ok", ""}},
			puntero:  "/esquema_ui/orden/1",
			contiene: "no vacío",
		},
		{
			nombre:   "secciones no es lista",
			ui:       map[string]any{"secciones": map[string]any{}},
			puntero:  "/esquema_ui/secciones",
			contiene: "lista de secciones",
		},
		{
			nombre:   "sección sin título",
			ui:       map[string]any{"secciones": []any{map[string]any{"campos": []any{"a"}}}},
			puntero:  "/esquema_ui/secciones/0/titulo",
			contiene: "obligatorio",
		},
		{
			nombre:   "sección con descripción no texto",
			ui:       map[string]any{"secciones": []any{map[string]any{"titulo": "S1", "descripcion": 123, "campos": []any{"a"}}}},
			puntero:  "/esquema_ui/secciones/0/descripcion",
			contiene: "Debe ser texto",
		},
		{
			nombre:   "sección con campos inválidos",
			ui:       map[string]any{"secciones": []any{map[string]any{"titulo": "S1", "campos": []any{42}}}},
			puntero:  "/esquema_ui/secciones/0/campos/0",
			contiene: "no vacío",
		},
		{
			nombre:   "campos no es objeto",
			ui:       map[string]any{"campos": []any{"a"}},
			puntero:  "/esquema_ui/campos",
			contiene: "objeto",
		},
		{
			nombre:   "configuración de campo no es objeto",
			ui:       map[string]any{"campos": map[string]any{"rut": "texto"}},
			puntero:  "/esquema_ui/campos/rut",
			contiene: "objeto",
		},
		{
			nombre:   "widget vacío",
			ui:       map[string]any{"campos": map[string]any{"rut": map[string]any{"widget": "   "}}},
			puntero:  "/esquema_ui/campos/rut/widget",
			contiene: "no vacío",
		},
		{
			nombre:   "etiqueta no texto",
			ui:       map[string]any{"campos": map[string]any{"rut": map[string]any{"etiqueta": true}}},
			puntero:  "/esquema_ui/campos/rut/etiqueta",
			contiene: "Debe ser texto",
		},
		{
			nombre:   "visible_si no es objeto",
			ui:       map[string]any{"campos": map[string]any{"correo": map[string]any{"visible_si": "si"}}},
			puntero:  "/esquema_ui/campos/correo/visible_si",
			contiene: "campo e igual",
		},
		{
			nombre:   "visible_si sin campo",
			ui:       map[string]any{"campos": map[string]any{"correo": map[string]any{"visible_si": map[string]any{"igual": true}}}},
			puntero:  "/esquema_ui/campos/correo/visible_si/campo",
			contiene: "obligatorio",
		},
		{
			nombre:   "visible_si sin igual",
			ui:       map[string]any{"campos": map[string]any{"correo": map[string]any{"visible_si": map[string]any{"campo": "recomendaria"}}}},
			puntero:  "/esquema_ui/campos/correo/visible_si/igual",
			contiene: "obligatorio",
		},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := service.ValidarEsquemaUI(c.ui)
			errores := erroresDe(t, err)
			require.Contains(t, errores, c.puntero, "errores: %v", errores)
			assert.Contains(t, errores[c.puntero], c.contiene)
		})
	}
}

func TestServicioFormulariosRechazaEsquemaUIInvalido(t *testing.T) {
	ctx := context.Background()
	svc := service.NuevoServicioFormularios(memoria.NuevoRepositorioFormularios())

	form, err := svc.CrearFormulario(ctx, service.CrearFormularioEntrada{
		Nombre: "Prueba esquema UI",
	})
	require.NoError(t, err)

	// CrearVersion rechaza esquema_ui inválido.
	_, err = svc.CrearVersion(ctx, service.CrearVersionEntrada{
		FormularioID: form.ID,
		Esquema:      map[string]any{"type": "object", "properties": map[string]any{"a": map[string]any{"type": "string"}}},
		EsquemaUI:    map[string]any{"orden": "no-es-lista"},
	})
	assert.Contains(t, erroresDe(t, err), "/esquema_ui/orden")

	// Crear borrador válido y rechazar EditarVersion con esquema_ui inválido.
	ver, err := svc.CrearVersion(ctx, service.CrearVersionEntrada{
		FormularioID: form.ID,
		Esquema:      map[string]any{"type": "object", "properties": map[string]any{"a": map[string]any{"type": "string"}}},
		EsquemaUI:    map[string]any{"orden": []any{"a"}},
	})
	require.NoError(t, err)

	_, err = svc.EditarVersion(ctx, service.EditarVersionEntrada{
		FormularioID: form.ID,
		VersionID:    ver.ID,
		Esquema:      ver.Esquema,
		EsquemaUI:    map[string]any{"secciones": []any{map[string]any{"titulo": ""}}},
	})
	errores := erroresDe(t, err)
	assert.Contains(t, errores, "/esquema_ui/secciones/0/titulo")
	assert.Contains(t, errores, "/esquema_ui/secciones/0/campos")
}

// MF-32: un borrador puede nombrar campos que aún no existen, pero no se puede publicar así.
func TestPublicarRechazaEsquemaUIDesalineado(t *testing.T) {
	ctx := context.Background()
	svc := service.NuevoServicioFormularios(memoria.NuevoRepositorioFormularios())
	form, err := svc.CrearFormulario(ctx, service.CrearFormularioEntrada{Nombre: "Prueba desalineado"})
	require.NoError(t, err)
	esquema := map[string]any{"type": "object", "properties": map[string]any{
		"a": map[string]any{"type": "string"}, "b": map[string]any{"type": "boolean"},
	}}
	ver, err := svc.CrearVersion(ctx, service.CrearVersionEntrada{
		FormularioID: form.ID,
		Esquema:      esquema,
		EsquemaUI: map[string]any{
			"orden":     []any{"a", "x1"},
			"secciones": []any{map[string]any{"titulo": "S", "campos": []any{"x2", "b"}}},
			"campos": map[string]any{
				"x3": map[string]any{"widget": "texto"},
				"a":  map[string]any{"visible_si": map[string]any{"campo": "x4", "igual": true}},
			},
		},
	})
	require.NoError(t, err)

	_, err = svc.PublicarVersion(ctx, form.ID, ver.ID, "")
	errores := erroresDe(t, err)
	assert.Len(t, errores, 4)
	for _, puntero := range []string{
		"/esquema_ui/orden/1", "/esquema_ui/secciones/0/campos/0",
		"/esquema_ui/campos/x3", "/esquema_ui/campos/a/visible_si/campo",
	} {
		assert.Contains(t, errores, puntero)
	}
	sigue, err := svc.ObtenerVersion(ctx, form.ID, ver.ID)
	require.NoError(t, err)
	assert.Equal(t, service.EstadoVersionBorrador, sigue.Estado)

	_, err = svc.EditarVersion(ctx, service.EditarVersionEntrada{
		FormularioID: form.ID, VersionID: ver.ID, Esquema: esquema,
		EsquemaUI: map[string]any{
			"orden":  []any{"a", "b"},
			"campos": map[string]any{"a": map[string]any{"visible_si": map[string]any{"campo": "b", "igual": true}}},
		},
	})
	require.NoError(t, err)
	publicada, err := svc.PublicarVersion(ctx, form.ID, ver.ID, "")
	require.NoError(t, err)
	assert.Equal(t, service.EstadoVersionPublicada, publicada.Estado)
}
