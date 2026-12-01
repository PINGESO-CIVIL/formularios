package esquema_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service/esquema"
)

func esquemaCompletoEjemplo() map[string]any {
	return map[string]any{
		"$schema": esquema.URIDraft202012,
		"type":    "object",
		"$defs": map[string]any{
			"contacto": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"correo": map[string]any{"type": "string", "format": "email"},
					"rut":    map[string]any{"type": "string", "format": "rut"},
				},
				"required": []any{"rut"},
			},
		},
		"properties": map[string]any{
			"calificacion": map[string]any{
				"type":    "integer",
				"minimum": 1,
				"maximum": 5,
			},
			"recomendaria": map[string]any{
				"type": "boolean",
			},
			"correo_contacto": map[string]any{
				"type":   "string",
				"format": "email",
			},
			"rut": map[string]any{
				"type":   "string",
				"format": "rut",
			},
			"fecha": map[string]any{
				"type":   "string",
				"format": "date",
			},
			"comentario": map[string]any{
				"type":      "string",
				"minLength": 3,
				"maxLength": 200,
			},
			"etiquetas": map[string]any{
				"type":        "array",
				"items":       map[string]any{"type": "string", "enum": []any{"rapido", "claro", "amable"}},
				"minItems":    1,
				"maxItems":    2,
				"uniqueItems": true,
			},
			"acepta_terminos": map[string]any{
				"type":  "boolean",
				"const": true,
			},
			"titular": map[string]any{
				"$ref": "#/$defs/contacto",
			},
		},
		"required":             []any{"calificacion", "rut", "acepta_terminos"},
		"additionalProperties": false,
		"if": map[string]any{
			"required": []any{"recomendaria"},
			"properties": map[string]any{
				"recomendaria": map[string]any{"const": false},
			},
		},
		"then": map[string]any{
			"required": []any{"correo_contacto"},
		},
	}
}

func punterosDe(t *testing.T, err error) map[string]string {
	t.Helper()
	var errVal *esquema.ErrorValidacion
	require.ErrorAs(t, err, &errVal)
	require.NotEmpty(t, errVal.Errores)
	resultado := make(map[string]string, len(errVal.Errores))
	for _, campo := range errVal.Errores {
		resultado[campo.Puntero] = campo.Mensaje
	}
	return resultado
}

func TestFormatosRegistradosIncluyeRUT(t *testing.T) {
	formatos := esquema.FormatosRegistrados()
	require.NotEmpty(t, formatos)
	encontrado := false
	for _, f := range formatos {
		if f.Nombre == esquema.FormatoRUT {
			encontrado = true
			assert.NotEmpty(t, f.Descripcion)
			assert.NotNil(t, f.Validar)
		}
	}
	assert.True(t, encontrado, "el formato rut debe estar registrado en el catálogo central")
}

func TestValidarRUT(t *testing.T) {
	validos := []string{
		"12345678-5",
		"12.345.678-5",
		"11111111-1",
		"7654321-6",
		"7.654.321-6",
		"12345670-K",
		"12345670-k",
		"12.345.670-K",
		"12345675-0",
	}
	for _, rut := range validos {
		t.Run("valido/"+rut, func(t *testing.T) {
			assert.NoError(t, esquema.ValidarRUT(rut))
		})
	}

	invalidos := []string{
		"",
		"12345678-0",
		"12345678-K",
		"123456785",
		"01234567-8",
		"12a45678-5",
		"1.23.45678-5",
		"12..345.678-5",
		"123456789-5",
		"12345678--5",
		" 12345678-5 ",
		"-5",
	}
	for _, rut := range invalidos {
		t.Run("invalido/"+rut, func(t *testing.T) {
			err := esquema.ValidarRUT(rut)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "RUT")
		})
	}
}

func TestCompilarEsquemaValidoYRechazoDeMetaEsquema(t *testing.T) {
	t.Run("compila esquema 2020-12 completo con $defs y formatos", func(t *testing.T) {
		compilado, err := esquema.Compilar(esquemaCompletoEjemplo())
		require.NoError(t, err)
		require.NotNil(t, compilado)
	})

	t.Run("compila esquema válido sin declarar $schema explícito", func(t *testing.T) {
		compilado, err := esquema.Compilar(map[string]any{
			"type":       "object",
			"properties": map[string]any{"nombre": map[string]any{"type": "string", "maxLength": 100}},
		})
		require.NoError(t, err)
		require.NotNil(t, compilado)
	})

	t.Run("rechaza esquema nulo", func(t *testing.T) {
		_, err := esquema.Compilar(nil)
		punteros := punterosDe(t, err)
		assert.Contains(t, punteros, "/esquema")
	})

	t.Run("rechaza raíz distinta de object y properties no objeto", func(t *testing.T) {
		_, err := esquema.Compilar(map[string]any{
			"type":       "array",
			"properties": "no-es-objeto",
		})
		punteros := punterosDe(t, err)
		assert.Contains(t, punteros, "/esquema/type")
		assert.Contains(t, punteros, "/esquema/properties")
	})

	t.Run("rechaza borrador distinto a 2020-12", func(t *testing.T) {
		_, err := esquema.Compilar(map[string]any{
			"$schema": "http://json-schema.org/draft-07/schema#",
			"type":    "object",
		})
		punteros := punterosDe(t, err)
		assert.Contains(t, punteros, "/esquema/$schema")
		assert.Contains(t, punteros["/esquema/$schema"], "2020-12")
	})

	t.Run("meta-validación 2020-12 rechaza palabras clave con tipo incorrecto", func(t *testing.T) {
		_, err := esquema.Compilar(map[string]any{
			"$schema": esquema.URIDraft202012,
			"type":    "object",
			"properties": map[string]any{
				"edad": map[string]any{
					"type":    "integer",
					"minimum": "no-es-numero",
				},
			},
			"required": "deberia-ser-lista",
		})
		punteros := punterosDe(t, err)
		assert.Contains(t, punteros, "/esquema/properties/edad/minimum")
		assert.Contains(t, punteros, "/esquema/required")
	})

	t.Run("rechaza regex inválida en pattern", func(t *testing.T) {
		_, err := esquema.Compilar(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"codigo": map[string]any{"type": "string", "pattern": "[sin-cierre"},
			},
		})
		var errVal *esquema.ErrorValidacion
		require.ErrorAs(t, err, &errVal)
		require.NotEmpty(t, errVal.Errores)
	})

	t.Run("rechaza referencia interna inexistente", func(t *testing.T) {
		_, err := esquema.Compilar(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"titular": map[string]any{"$ref": "#/$defs/no_existe"},
			},
		})
		punteros := punterosDe(t, err)
		assert.Contains(t, punteros, "/esquema")
		assert.Contains(t, punteros["/esquema"], "$ref")
	})
}

func TestCompilarRechazaEsquemasEnormesProfundosYReferenciasExternas(t *testing.T) {
	t.Run("rechaza esquema mayor a MaxBytesEsquema", func(t *testing.T) {
		_, err := esquema.Compilar(map[string]any{
			"type":        "object",
			"description": strings.Repeat("a", esquema.MaxBytesEsquema+1024),
		})
		punteros := punterosDe(t, err)
		assert.Contains(t, punteros, "/esquema")
		assert.Contains(t, punteros["/esquema"], "256 KiB")
	})

	t.Run("rechaza más de MaxPropiedadesRaiz propiedades", func(t *testing.T) {
		props := make(map[string]any, esquema.MaxPropiedadesRaiz+1)
		for i := range esquema.MaxPropiedadesRaiz + 1 {
			props[fmt.Sprintf("campo_%d", i)] = map[string]any{"type": "string"}
		}
		_, err := esquema.Compilar(map[string]any{
			"type":       "object",
			"properties": props,
		})
		punteros := punterosDe(t, err)
		assert.Contains(t, punteros, "/esquema/properties")
	})

	t.Run("rechaza profundidad mayor a MaxProfundidadEsquema", func(t *testing.T) {
		nodo := map[string]any{"type": "string"}
		for range esquema.MaxProfundidadEsquema {
			nodo = map[string]any{
				"type":       "object",
				"properties": map[string]any{"hijo": nodo},
			}
		}
		_, err := esquema.Compilar(nodo)
		var errVal *esquema.ErrorValidacion
		require.ErrorAs(t, err, &errVal)
		require.NotEmpty(t, errVal.Errores)
		assert.Contains(t, errVal.Errores[0].Mensaje, "profundidad máxima")
		assert.True(t, strings.HasPrefix(errVal.Errores[0].Puntero, "/esquema/"))
	})

	t.Run("rechaza exceso de nodos", func(t *testing.T) {
		props := make(map[string]any, 100)
		opciones := make([]any, 60)
		for i := range opciones {
			opciones[i] = fmt.Sprintf("v%d", i)
		}
		for i := range 100 {
			props[fmt.Sprintf("c%d", i)] = map[string]any{"type": "string", "enum": opciones}
		}
		_, err := esquema.Compilar(map[string]any{
			"type":       "object",
			"properties": props,
		})
		punteros := punterosDe(t, err)
		assert.Contains(t, punteros, "/esquema")
		assert.Contains(t, punteros["/esquema"], "nodos")
	})

	referenciasProhibidas := []struct {
		nombre string
		campo  string
		valor  string
	}{
		{"https", "$ref", "https://malicioso.ejemplo/esquema.json"},
		{"http", "$ref", "http://169.254.169.254/latest/meta-data/"},
		{"file", "$ref", "file:///etc/passwd"},
		{"relativa", "$ref", "otro-esquema.json"},
		{"dynamicRef externo", "$dynamicRef", "https://malicioso.ejemplo/dinamico.json"},
	}
	for _, caso := range referenciasProhibidas {
		t.Run("rechaza $ref externo/"+caso.nombre, func(t *testing.T) {
			_, err := esquema.Compilar(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"campo": map[string]any{caso.campo: caso.valor},
				},
			})
			punteros := punterosDe(t, err)
			esperado := "/esquema/properties/campo/" + caso.campo
			assert.Contains(t, punteros, esperado)
			assert.Contains(t, punteros[esperado], "referencias externas")
		})
	}

	t.Run("rechaza $id con URI externa", func(t *testing.T) {
		_, err := esquema.Compilar(map[string]any{
			"$id":        "https://externo.ejemplo/base.json",
			"type":       "object",
			"properties": map[string]any{"nombre": map[string]any{"type": "string"}},
		})
		punteros := punterosDe(t, err)
		assert.Contains(t, punteros, "/esquema/$id")
	})

	t.Run("permite una propiedad llamada literalmente $ref o required", func(t *testing.T) {
		compilado, err := esquema.Compilar(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"$ref":     map[string]any{"type": "string"},
				"required": map[string]any{"type": "boolean"},
			},
			"required": []any{"required"},
		})
		require.NoError(t, err)
		require.NoError(t, compilado.ValidarBorrador(map[string]any{"required": true}))
		require.Error(t, compilado.ValidarBorrador(map[string]any{"required": "no-booleano"}))
	})
}

func TestValidacionCompletaYParcial(t *testing.T) {
	compilado, err := esquema.Compilar(esquemaCompletoEjemplo())
	require.NoError(t, err)

	t.Run("envío completo válido pasa sin errores", func(t *testing.T) {
		datos := map[string]any{
			"calificacion":    5,
			"recomendaria":    true,
			"rut":             "12345678-5",
			"fecha":           "2026-12-01",
			"comentario":      "Excelente atención",
			"etiquetas":       []string{"rapido", "claro"},
			"acepta_terminos": true,
			"titular": map[string]any{
				"rut":    "12.345.670-K",
				"correo": "persona@ejemplo.cl",
			},
		}
		assert.NoError(t, compilado.ValidarEnvio(datos))
	})

	t.Run("envío completo rechaza faltantes, tipos, rangos, formatos y adicionales en español", func(t *testing.T) {
		datos := map[string]any{
			"calificacion":    8,
			"recomendaria":    false,
			"rut":             "12345678-0",
			"fecha":           "2026-99-99",
			"comentario":      "ok",
			"etiquetas":       []any{"rapido", "rapido"},
			"acepta_terminos": false,
			"titular":         map[string]any{"correo": "no-es-correo"},
			"campo_extra":     "prohibido",
		}
		err := compilado.ValidarEnvio(datos)
		punteros := punterosDe(t, err)

		assert.Contains(t, punteros["/datos/calificacion"], "menor o igual a 5")
		assert.Contains(t, punteros["/datos/correo_contacto"], "obligatorio")
		assert.Contains(t, punteros["/datos/rut"], "RUT")
		assert.Contains(t, punteros["/datos/fecha"], "fecha")
		assert.Contains(t, punteros["/datos/comentario"], "al menos 3 caracteres")
		assert.Contains(t, punteros["/datos/etiquetas"], "duplicados")
		assert.Contains(t, punteros["/datos/acepta_terminos"], "verdadero")
		assert.Contains(t, punteros["/datos/titular/rut"], "obligatorio")
		assert.Contains(t, punteros["/datos/titular/correo"], "correo electrónico")
		assert.Contains(t, punteros["/datos/campo_extra"], "no está permitido")
	})

	t.Run("modo parcial permite borrador vacío o incompleto sin obligatorios", func(t *testing.T) {
		assert.NoError(t, compilado.ValidarBorrador(nil))
		assert.NoError(t, compilado.ValidarBorrador(map[string]any{}))
		assert.NoError(t, compilado.ValidarBorrador(map[string]any{
			"recomendaria": false,
			"comentario":   "Avance parcial",
			"titular":      map[string]any{"correo": "avance@ejemplo.cl"},
		}))
	})

	t.Run("modo parcial sigue validando tipos, formatos y restricciones de los campos informados", func(t *testing.T) {
		err := compilado.ValidarBorrador(map[string]any{
			"calificacion": "no-es-entero",
			"rut":          "12345678-9",
			"campo_extra":  123,
		})
		punteros := punterosDe(t, err)
		assert.Contains(t, punteros["/datos/calificacion"], "número entero")
		assert.Contains(t, punteros["/datos/rut"], "RUT")
		assert.Contains(t, punteros["/datos/campo_extra"], "no está permitido")
		assert.NotContains(t, punteros, "/datos/acepta_terminos", "en borrador no se exigen obligatorios")
	})
}

func TestTraduccionesPalabrasClaveYEscapadoRFC6901(t *testing.T) {
	compilado, err := esquema.Compilar(map[string]any{
		"$schema": esquema.URIDraft202012,
		"type":    "object",
		"properties": map[string]any{
			"a/b~c":    map[string]any{"type": "string", "pattern": "^[A-Z]{3}$"},
			"monto":    map[string]any{"type": "number", "exclusiveMinimum": 0, "exclusiveMaximum": 100, "multipleOf": 5},
			"opcion":   map[string]any{"type": "string", "enum": []any{"uno", "dos"}},
			"dispara":  map[string]any{"type": "string"},
			"requiere": map[string]any{"type": "string"},
		},
		"dependentRequired": map[string]any{
			"dispara": []any{"requiere"},
		},
		"minProperties": 2,
	})
	require.NoError(t, err)

	err = compilado.ValidarEnvio(map[string]any{
		"a/b~c":   "min",
		"monto":   0,
		"opcion":  "tres",
		"dispara": "si",
	})
	punteros := punterosDe(t, err)
	assert.Contains(t, punteros["/datos/a~1b~0c"], "patrón")
	assert.Contains(t, punteros["/datos/monto"], "mayor que 0")
	assert.Contains(t, punteros["/datos/opcion"], "uno, dos")
	assert.Contains(t, punteros["/datos/requiere"], "obligatorio")

	// En borrador se omiten dependentRequired y minProperties, pero el patrón sí se valida.
	assert.NoError(t, compilado.ValidarBorrador(map[string]any{"dispara": "si"}))
	errBorrador := compilado.ValidarBorrador(map[string]any{"monto": 100})
	punterosBorrador := punterosDe(t, errBorrador)
	assert.Contains(t, punterosBorrador["/datos/monto"], "menor que 100")
}
