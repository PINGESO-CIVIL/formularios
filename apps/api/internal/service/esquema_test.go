package service_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
)

// Validación JSON Schema 2020-12 (issue #10): esquemas al crear/editar/publicar
// (RN-FOR-08, MF-28) y contenido de respuestas (RN-FOR-06, MF-25).

func esquemaFicha() map[string]any {
	return map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"nombre":       map[string]any{"type": "string", "minLength": 2, "maxLength": 40},
			"rut":          map[string]any{"type": "string", "format": "rut"},
			"correo":       map[string]any{"type": "string", "format": "email"},
			"nacimiento":   map[string]any{"type": "string", "format": "date"},
			"calificacion": map[string]any{"type": "integer", "minimum": 1, "maximum": 5},
			"acepta":       map[string]any{"type": "boolean", "const": true},
			"canal":        map[string]any{"enum": []any{"web", "correo"}},
			"direccion": map[string]any{
				"type":       "object",
				"properties": map[string]any{"calle": map[string]any{"type": "string"}},
				"required":   []any{"calle"},
			},
			"intereses": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "maxItems": 3},
		},
		"required":             []any{"nombre", "rut", "acepta"},
		"additionalProperties": false,
	}
}

func erroresDe(t *testing.T, err error) map[string]string {
	t.Helper()
	var ev *service.ErrorValidacion
	require.ErrorAs(t, err, &ev)
	porPuntero := map[string]string{}
	for _, e := range ev.Errores {
		porPuntero[e.Puntero] = e.Mensaje
	}
	return porPuntero
}

func TestCompilarEsquemaAceptaEsquemasValidos(t *testing.T) {
	casos := map[string]map[string]any{
		"ficha con formatos": esquemaFicha(),
		"sin $schema (2020-12 por defecto)": {"type": "object", "properties": map[string]any{
			"x": map[string]any{"type": "string"},
		}},
		"$ref interno a $defs": {
			"type":       "object",
			"$defs":      map[string]any{"texto": map[string]any{"type": "string", "maxLength": 10}},
			"properties": map[string]any{"a": map[string]any{"$ref": "#/$defs/texto"}},
		},
	}
	for nombre, esquema := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, err := service.CompilarEsquema(esquema)
			require.NoError(t, err)
		})
	}
}

// MF-28: esquemas inválidos, con referencias externas o patológicos se rechazan con
// errores por campo desde /esquema.
func TestCompilarEsquemaRechazaEsquemasInvalidos(t *testing.T) {
	profundo := map[string]any{"type": "string"}
	for range 20 {
		profundo = map[string]any{"type": "object", "properties": map[string]any{"x": profundo}}
	}
	casos := []struct {
		nombre   string
		esquema  map[string]any
		puntero  string
		contiene string
	}{
		{"raíz que no es objeto", map[string]any{"type": "array"}, "/esquema/type", `"type": "object"`},
		{"tipo inexistente", map[string]any{"type": "object", "properties": map[string]any{
			"x": map[string]any{"type": "texto"}}}, "/esquema/properties/x/type", "Debe ser"},
		{"largo negativo", map[string]any{"type": "object", "properties": map[string]any{
			"x": map[string]any{"type": "string", "minLength": -1}}}, "/esquema/properties/x/minLength", "mayor o igual a 0"},
		{"$ref externo por HTTP", map[string]any{"type": "object", "properties": map[string]any{
			"x": map[string]any{"$ref": "https://ejemplo.invalid/esquema.json"}}}, "/esquema", "mismo esquema"},
		{"$ref a un archivo local", map[string]any{"type": "object", "properties": map[string]any{
			"x": map[string]any{"$ref": "file:///etc/passwd"}}}, "/esquema", "mismo esquema"},
		{"otra versión de JSON Schema", map[string]any{"$schema": "http://json-schema.org/draft-07/schema#",
			"type": "object"}, "/esquema/$schema", "2020-12"},
		{"expresión regular inválida", map[string]any{"type": "object", "properties": map[string]any{
			"x": map[string]any{"type": "string", "pattern": "("}}}, "/esquema/properties/x/pattern", "expresión regular"},
		{"anidación excesiva", map[string]any{"type": "object", "properties": map[string]any{"x": profundo}},
			"/esquema", "niveles de anidación"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := service.CompilarEsquema(c.esquema)
			errores := erroresDe(t, err)
			require.Contains(t, errores, c.puntero, "errores: %v", errores)
			assert.Contains(t, errores[c.puntero], c.contiene)
		})
	}
}

// RN-FOR-06, MF-25: el envío exige el esquema completo con errores por campo en español.
func TestValidarContenidoCompleto(t *testing.T) {
	compilado, err := service.CompilarEsquema(esquemaFicha())
	require.NoError(t, err)

	valido := map[string]any{
		"nombre": "Ana", "rut": "12.345.678-5", "correo": "ana@ejemplo.cl", "nacimiento": "2001-02-28",
		"calificacion": 5, "acepta": true, "canal": "web", "direccion": map[string]any{"calle": "Alameda"},
		"intereses": []any{"arte"},
	}
	require.NoError(t, compilado.Validar(valido, service.ValidacionCompleta))

	invalido := map[string]any{
		"nombre": "A", "rut": "12.345.678-K", "correo": "secreto-sin-arroba", "nacimiento": "2001-02-30",
		"calificacion": 9, "acepta": false, "canal": "fax", "direccion": map[string]any{},
		"intereses": []any{"a", 2, "c", "d"}, "campo_extra": "x",
	}
	errores := erroresDe(t, compilado.Validar(invalido, service.ValidacionCompleta))
	esperados := map[string]string{
		"/datos/nombre":          "Debe tener al menos 2 caracteres.",
		"/datos/rut":             "Debe ser un RUT válido, con guion y dígito verificador (por ejemplo, 12.345.678-5).",
		"/datos/correo":          "Debe ser un correo electrónico válido.",
		"/datos/nacimiento":      "Debe ser una fecha con formato AAAA-MM-DD.",
		"/datos/calificacion":    "Debe ser menor o igual a 5.",
		"/datos/acepta":          "Debe tener el valor true.",
		"/datos/canal":           "Debe ser uno de los valores permitidos.",
		"/datos/direccion/calle": "Este campo es obligatorio.",
		"/datos/intereses":       "Debe tener como máximo 3 elementos.",
		"/datos/intereses/1":     "Debe ser texto.",
		"/datos/campo_extra":     "Este campo no está permitido en el formulario.",
	}
	assert.Equal(t, esperados, errores)

	errores = erroresDe(t, compilado.Validar(map[string]any{}, service.ValidacionCompleta))
	assert.Equal(t, map[string]string{
		"/datos/nombre": "Este campo es obligatorio.",
		"/datos/rut":    "Este campo es obligatorio.",
		"/datos/acepta": "Este campo es obligatorio.",
	}, errores)
}

// Borradores: se validan tipos y formatos de lo que viene, pero pueden faltar campos
// obligatorios (también los anidados).
func TestValidarContenidoParcial(t *testing.T) {
	compilado, err := service.CompilarEsquema(esquemaFicha())
	require.NoError(t, err)

	require.NoError(t, compilado.Validar(map[string]any{}, service.ValidacionParcial))
	require.NoError(t, compilado.Validar(nil, service.ValidacionParcial))
	require.NoError(t, compilado.Validar(map[string]any{
		"nombre": "Ana", "direccion": map[string]any{},
	}, service.ValidacionParcial))

	errores := erroresDe(t, compilado.Validar(map[string]any{
		"calificacion": "cinco", "correo": "malo",
	}, service.ValidacionParcial))
	assert.Equal(t, map[string]string{
		"/datos/calificacion": "Debe ser un número entero.",
		"/datos/correo":       "Debe ser un correo electrónico válido.",
	}, errores)
}

// RN-FOR-10: los errores no repiten el valor enviado, que puede ser sensible.
func TestErroresDeContenidoNoExponenValores(t *testing.T) {
	compilado, err := service.CompilarEsquema(esquemaFicha())
	require.NoError(t, err)
	err = compilado.Validar(map[string]any{
		"nombre": "Ana", "rut": "99.999.999-1", "acepta": true, "correo": "dato-sensible-123",
	}, service.ValidacionCompleta)
	var ev *service.ErrorValidacion
	require.ErrorAs(t, err, &ev)
	for _, e := range ev.Errores {
		assert.Nil(t, e.Valor)
		assert.NotContains(t, e.Mensaje, "dato-sensible-123")
		assert.NotContains(t, e.Mensaje, "99.999.999-1")
	}
}

func TestFormatoRUT(t *testing.T) {
	compilado, err := service.CompilarEsquema(map[string]any{
		"type": "object", "properties": map[string]any{"rut": map[string]any{"type": "string", "format": "rut"}},
	})
	require.NoError(t, err)
	validos := []string{"12.345.678-5", "12345678-5", "11.111.111-1", "7.654.321-6", "1-9",
		"10.000.013-K", "10000027-k", "10.000.004-0"}
	invalidos := []string{"12.345.678-4", "12345678", "12.345.6785", "1234.5678-5", "0-0",
		"10.000.013-1", "12.345.678-", "abc-5", " 12345678-5"}
	for _, rut := range validos {
		assert.NoError(t, compilado.Validar(map[string]any{"rut": rut}, service.ValidacionCompleta), rut)
	}
	for _, rut := range invalidos {
		assert.Error(t, compilado.Validar(map[string]any{"rut": rut}, service.ValidacionCompleta), rut)
	}
}

// MF-28: un esquema no puede hacer que el servidor lea archivos locales, aunque sean
// JSON válido (sin el cargador propio, la biblioteca los cargaría con file://).
func TestCompilarEsquemaNoLeeArchivosLocales(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "secreto.json")
	require.NoError(t, os.WriteFile(ruta, []byte(`{"type":"string","description":"contenido local"}`), 0o600))
	_, err := service.CompilarEsquema(map[string]any{"type": "object", "properties": map[string]any{
		"x": map[string]any{"$ref": "file://" + filepath.ToSlash(ruta)},
	}})
	errores := erroresDe(t, err)
	assert.Contains(t, errores["/esquema"], "mismo esquema")
}

func TestValidarDatosCompilaYValida(t *testing.T) {
	err := service.ValidarDatos(esquemaFicha(), map[string]any{"nombre": "Ana"}, service.ValidacionParcial)
	require.NoError(t, err)

	err = service.ValidarDatos(esquemaFicha(), map[string]any{"nombre": "Ana"}, service.ValidacionCompleta)
	assert.Contains(t, erroresDe(t, err), "/datos/rut")

	err = service.ValidarDatos(map[string]any{"type": "array"}, map[string]any{}, service.ValidacionCompleta)
	require.Error(t, err)
	var ev *service.ErrorValidacion
	assert.False(t, errors.As(err, &ev), "un esquema guardado inválido es un error interno, no un 422")
}
