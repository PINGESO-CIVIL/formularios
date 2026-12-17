package usuariosroles_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/externos/usuariosroles"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

type esquema struct {
	Ref         string             `yaml:"$ref"`
	Tipo        any                `yaml:"type"`
	Formato     string             `yaml:"format"`
	Ejemplos    []any              `yaml:"examples"`
	Enum        []any              `yaml:"enum"`
	Propiedades map[string]esquema `yaml:"properties"`
	Items       *esquema           `yaml:"items"`
}

type contenido struct {
	Tipos map[string]struct {
		Esquema esquema `yaml:"schema"`
	} `yaml:"content"`
}

type operacion struct {
	ID         string               `yaml:"operationId"`
	Cuerpo     contenido            `yaml:"requestBody"`
	Respuestas map[string]contenido `yaml:"responses"`
}

type contrato struct {
	Rutas       map[string]map[string]operacion `yaml:"paths"`
	Componentes struct {
		Esquemas map[string]esquema `yaml:"schemas"`
	} `yaml:"components"`
}

type transporte func(*http.Request) (*http.Response, error)

func (f transporte) Do(solicitud *http.Request) (*http.Response, error) {
	return f(solicitud)
}

const identificador = "537449ae-560a-462c-8fea-5585cecd2030"
const servidor = "https://usuarios-roles.test"

// La fuente de las rutas, estados y ejemplos es el contrato versionado de PT6.
// La prueba recorre el cliente público sin depender de la red ni duplicar ese contrato.
func TestClienteCoincideConContratoUsuariosRoles(t *testing.T) {
	var spec contrato
	datos, err := os.ReadFile("../../../../../contracts/externos/usuarios-roles.yaml")
	require.NoError(t, err)
	require.NoError(t, yaml.Unmarshal(datos, &spec))
	require.NotEmpty(t, spec.Rutas)

	for ruta, metodos := range spec.Rutas {
		for verbo, op := range metodos {
			if op.ID == "" {
				continue
			}
			t.Run(op.ID, func(t *testing.T) {
				cuerpo := spec.cuerpoSolicitud(t, op)
				require.NotEmpty(t, op.Respuestas)
				for codigo, respuesta := range op.Respuestas {
					t.Run(codigo, func(t *testing.T) {
						verificarRespuesta(t, spec, ruta, verbo, op.ID, codigo, cuerpo, respuesta)
					})
				}
				verificarFallasDeTransporte(t, ruta, op.ID, cuerpo)
			})
		}
	}
}

func verificarRespuesta(t *testing.T, spec contrato, ruta, verbo, id, codigo string, cuerpo []byte, respuesta contenido) {
	t.Helper()
	estado := http.StatusTeapot // Representa la respuesta OpenAPI "default".
	if codigo != "default" {
		var err error
		estado, err = strconv.Atoi(codigo)
		require.NoError(t, err)
	}

	if len(respuesta.Tipos) == 0 {
		probarSolicitud(t, ruta, verbo, id, codigo, "", estado, cuerpo, nil, false)
	}
	for tipo, definicion := range respuesta.Tipos {
		datos := spec.ejemploJSON(t, definicion.Esquema, estado)
		probarSolicitud(t, ruta, verbo, id, codigo, tipo, estado, cuerpo, datos, false)
		if estado >= 200 && estado < 300 && len(cuerpo) > 0 {
			probarSolicitud(t, ruta, verbo, id, codigo, tipo, estado, cuerpo, datos, true)
		}
		t.Run("JSON_malformado", func(t *testing.T) {
			probarSolicitud(t, ruta, verbo, id, codigo, tipo, estado, cuerpo, []byte("{"), false)
		})
	}
}

func probarSolicitud(t *testing.T, ruta, verbo, id, codigo, tipo string, estado int, cuerpo, datos []byte, crudo bool) {
	t.Helper()
	llamadas := 0
	cliente, err := usuariosroles.NewClientWithResponses(servidor, usuariosroles.WithHTTPClient(transporte(
		func(solicitud *http.Request) (*http.Response, error) {
			llamadas++
			require.Equal(t, strings.ToUpper(verbo), solicitud.Method)
			require.Equal(t, "usuarios-roles.test", solicitud.URL.Host)
			require.Equal(t, strings.ReplaceAll(ruta, "{id}", identificador), solicitud.URL.Path)
			require.Equal(t, "contrato-pt6", solicitud.Header.Get("X-Request-Id"))
			if id == "listarUsuarios" {
				require.Equal(t, url.Values{
					"pagina": {"2"}, "limite": {"10"}, "estado": {"activo"}, "correo": {"ana+demo@example.test"},
				}, solicitud.URL.Query())
			} else {
				require.Empty(t, solicitud.URL.RawQuery)
			}
			if len(cuerpo) != 0 {
				require.Equal(t, "application/json", solicitud.Header.Get("Content-Type"))
				defer solicitud.Body.Close()
				enviado, err := io.ReadAll(solicitud.Body)
				require.NoError(t, err)
				require.JSONEq(t, string(cuerpo), string(enviado))
			} else {
				require.Nil(t, solicitud.Body)
			}
			return &http.Response{
				StatusCode: estado,
				Header:     http.Header{"Content-Type": {tipo}},
				Body:       io.NopCloser(bytes.NewReader(datos)),
			}, nil
		},
	)))
	require.NoError(t, err)
	valores := invocarOperacion(t, cliente, ruta, id, cuerpo, crudo,
		func(_ context.Context, solicitud *http.Request) error {
			solicitud.Header.Set("X-Request-Id", "contrato-pt6")
			return nil
		},
	)
	require.Equal(t, 1, llamadas)
	if len(datos) > 0 && !json.Valid(datos) {
		var sintaxis *json.SyntaxError
		err, _ := valores[1].Interface().(error)
		require.ErrorAs(t, err, &sintaxis)
		require.True(t, valores[0].IsNil())
		return
	}
	require.True(t, valores[1].IsNil(), "error de cliente: %v", valores[1].Interface())
	respuesta := valores[0].Elem()
	require.Equal(t, estado, respuesta.FieldByName("HTTPResponse").Interface().(*http.Response).StatusCode)
	require.Equal(t, string(datos), string(respuesta.FieldByName("Body").Bytes()))
	if tipo == "" {
		return
	}
	prefijo := "JSON"
	if tipo == "application/problem+json" {
		prefijo = "ApplicationproblemJSON"
	}
	if codigo == "default" {
		codigo = "Default"
	}
	modelo := respuesta.FieldByName(prefijo + codigo)
	require.True(t, modelo.IsValid(), "respuesta tipada para %s %s %s", id, tipo, codigo)
	require.False(t, modelo.IsNil())
	decodificado, err := json.Marshal(modelo.Interface())
	require.NoError(t, err)
	require.JSONEq(t, string(datos), string(decodificado))
}

func invocarOperacion(t *testing.T, cliente *usuariosroles.ClientWithResponses, ruta, id string, cuerpo []byte, crudo bool, editores ...usuariosroles.RequestEditorFn) []reflect.Value {
	t.Helper()
	nombre := strings.ToUpper(id[:1]) + id[1:]
	if crudo {
		nombre += "WithBody"
	}
	metodo := reflect.ValueOf(cliente).MethodByName(nombre + "WithResponse")
	require.True(t, metodo.IsValid(), "método para %s", id)
	args := []reflect.Value{reflect.ValueOf(t.Context())}
	if strings.Contains(ruta, "{id}") {
		args = append(args, reflect.ValueOf(uuid.MustParse(identificador)))
	}
	if id == "listarUsuarios" {
		pagina, limite, estado, correo := int64(2), int64(10), usuariosroles.ListarUsuariosParamsEstado("activo"), "ana+demo@example.test"
		args = append(args, reflect.ValueOf(&usuariosroles.ListarUsuariosParams{
			Pagina: &pagina, Limite: &limite, Estado: &estado, Correo: &correo,
		}))
	}
	if crudo {
		args = append(args, reflect.ValueOf("application/json"), reflect.ValueOf(bytes.NewReader(cuerpo)))
	} else if len(cuerpo) > 0 {
		solicitud := reflect.New(metodo.Type().In(len(args)))
		require.NoError(t, json.Unmarshal(cuerpo, solicitud.Interface()))
		args = append(args, solicitud.Elem())
	}
	return metodo.CallSlice(append(args, reflect.ValueOf(editores)))
}

func (spec contrato) cuerpoSolicitud(t *testing.T, op operacion) []byte {
	t.Helper()
	tipo, ok := op.Cuerpo.Tipos["application/json"]
	if !ok {
		require.Empty(t, op.Cuerpo.Tipos, "formato de la solicitud de %s", op.ID)
		return nil
	}
	return spec.ejemploJSON(t, tipo.Esquema, 0)
}

func (spec contrato) ejemploJSON(t *testing.T, definicion esquema, estado int) []byte {
	t.Helper()
	var ejemplo any
	if definicion.Ref == "#/components/schemas/ErrorModel" {
		ejemplo = map[string]any{
			"type": "about:blank", "title": http.StatusText(estado), "status": estado,
			"detail": "Respuesta documentada por el contrato de Usuarios y Roles.",
		}
	} else {
		ejemplo = spec.ejemplo(t, definicion)
	}
	datos, err := json.Marshal(ejemplo)
	require.NoError(t, err)
	return datos
}

func (spec contrato) ejemplo(t *testing.T, definicion esquema) any {
	t.Helper()
	if definicion.Ref != "" {
		referencia, ok := strings.CutPrefix(definicion.Ref, "#/components/schemas/")
		require.True(t, ok, "referencia interna: %s", definicion.Ref)
		esquema, ok := spec.Componentes.Esquemas[referencia]
		require.True(t, ok, "esquema: %s", referencia)
		return spec.ejemplo(t, esquema)
	}
	if len(definicion.Ejemplos) > 0 {
		return definicion.Ejemplos[0]
	}
	if len(definicion.Enum) > 0 {
		return definicion.Enum[0]
	}
	if definicion.Items != nil {
		return []any{spec.ejemplo(t, *definicion.Items)}
	}
	switch definicion.Tipo {
	case "object":
		objeto := make(map[string]any, len(definicion.Propiedades))
		for nombre, propiedad := range definicion.Propiedades {
			objeto[nombre] = spec.ejemplo(t, propiedad)
		}
		return objeto
	case "boolean":
		return true
	case "integer", "number":
		return 1
	case "string":
		switch definicion.Formato {
		case "date-time":
			return "2026-12-01T12:30:00Z"
		case "uuid":
			return identificador
		case "email":
			return "ana@example.test"
		default:
			return "ejemplo"
		}
	default:
		t.Fatalf("falta un ejemplo para el esquema de tipo %v", definicion.Tipo)
		return nil
	}
}

func verificarFallasDeTransporte(t *testing.T, ruta, id string, cuerpo []byte) {
	t.Helper()
	impedirEnvio := transporte(func(*http.Request) (*http.Response, error) {
		t.Error("la solicitud llegó al transporte pese al error previo")
		return nil, context.Canceled
	})
	t.Run("url_invalida", func(t *testing.T) {
		cliente, err := usuariosroles.NewClientWithResponses("https://[host", usuariosroles.WithHTTPClient(impedirEnvio))
		require.NoError(t, err)
		for _, crudo := range variantesSolicitud(cuerpo) {
			valores := invocarOperacion(t, cliente, ruta, id, cuerpo, crudo)
			require.True(t, valores[0].IsNil())
			err, _ := valores[1].Interface().(error)
			var errorURL *url.Error
			require.ErrorAs(t, err, &errorURL)
		}
	})
	t.Run("editor_rechaza_solicitud", func(t *testing.T) {
		falla := errors.New("no se pudo preparar la solicitud")
		cliente, err := usuariosroles.NewClientWithResponses(servidor,
			usuariosroles.WithHTTPClient(impedirEnvio),
			usuariosroles.WithRequestEditorFn(func(context.Context, *http.Request) error { return falla }),
		)
		require.NoError(t, err)
		for _, crudo := range variantesSolicitud(cuerpo) {
			exigirFalla(t, cliente, ruta, id, cuerpo, crudo, falla)
		}
	})
	t.Run("transporte_interrumpido", func(t *testing.T) {
		cliente, err := usuariosroles.NewClientWithResponses(servidor,
			usuariosroles.WithHTTPClient(transporte(func(*http.Request) (*http.Response, error) {
				return nil, context.DeadlineExceeded
			})),
		)
		require.NoError(t, err)
		exigirFalla(t, cliente, ruta, id, cuerpo, false, context.DeadlineExceeded)
	})
	t.Run("respuesta_truncada", func(t *testing.T) {
		cliente, err := usuariosroles.NewClientWithResponses(servidor,
			usuariosroles.WithHTTPClient(transporte(func(*http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK, Body: io.NopCloser(iotest.ErrReader(io.ErrUnexpectedEOF)),
				}, nil
			})),
		)
		require.NoError(t, err)
		exigirFalla(t, cliente, ruta, id, cuerpo, false, io.ErrUnexpectedEOF)
	})
}

func variantesSolicitud(cuerpo []byte) []bool {
	if len(cuerpo) > 0 {
		return []bool{false, true}
	}
	return []bool{false}
}

func exigirFalla(t *testing.T, cliente *usuariosroles.ClientWithResponses, ruta, id string, cuerpo []byte, crudo bool, esperado error) {
	t.Helper()
	valores := invocarOperacion(t, cliente, ruta, id, cuerpo, crudo)
	require.True(t, valores[0].IsNil())
	err, _ := valores[1].Interface().(error)
	require.ErrorIs(t, err, esperado)
}
