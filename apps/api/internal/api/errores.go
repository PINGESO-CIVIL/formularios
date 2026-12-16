package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"regexp"

	"github.com/danielgtaylor/huma/v2"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
)

const tipoContenidoProblema = "application/problem+json"

// mensajeErrorInterno es lo único que ve el cliente ante un error 500 (MF-41).
const mensajeErrorInterno = "Ocurrió un error interno al procesar la solicitud."

// credencialesEnURL detecta "usuario:clave@" dentro de una URL, para no escribirlas en
// el log aunque una causa técnica las traiga (DAS §8).
var credencialesEnURL = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://)[^\s/@:]+:[^\s/@]+@`)

// sinCredenciales tapa usuario y clave de cualquier URL que aparezca en texto.
func sinCredenciales(texto string) string {
	return credencialesEnURL.ReplaceAllString(texto, "${1}***:***@")
}

func init() {
	// Huma arma con esta función los errores que no son HTTP (500) y los que escribe el
	// middleware. Por defecto copia err.Error() en "errors" de la respuesta, así que un
	// error interno podría mostrar SQL, rutas o datos de conexión al cliente.
	huma.NewErrorWithContext = errorSinDetallesInternos
}

// errorSinDetallesInternos registra la causa de un error 5xx en el log, con el
// request_id de la petición, y responde un problem+json sin esa causa (DAS §6, MF-41).
// Los 4xx se arman como siempre: sus detalles (por ejemplo, los 422 por campo) son para
// quien hizo la petición.
func errorSinDetallesInternos(ctx huma.Context, estado int, mensaje string, errs ...error) huma.StatusError {
	if estado < http.StatusInternalServerError {
		return huma.NewError(estado, mensaje, errs...)
	}
	if causa := errors.Join(errs...); causa != nil {
		var contexto context.Context = context.Background()
		if ctx != nil {
			contexto = ctx.Context()
		}
		// Solo la causa técnica: nunca el cuerpo de la petición ni el contenido de una
		// respuesta (DAS §8).
		slog.Default().LogAttrs(contexto, slog.LevelError, "error interno",
			slog.String("request_id", RequestID(contexto)),
			slog.Int("estado", estado),
			slog.String("causa", sinCredenciales(causa.Error())),
		)
	}
	if estado == http.StatusInternalServerError {
		mensaje = mensajeErrorInterno
	}
	return huma.NewError(estado, mensaje)
}

// ErrorCampo describe un error de validación de entrada o de esquema de formulario
// asociado a un campo específico mediante un puntero JSON (RFC 6901).
type ErrorCampo struct {
	Location string `json:"location" example:"/datos/calificacion" doc:"Puntero JSON (RFC 6901) del campo con error"`
	Message  string `json:"message" example:"Debe ser un número entero entre 1 y 5." doc:"Mensaje de validación en español"`
	Value    any    `json:"value,omitempty" doc:"Valor recibido en el campo cuando no es sensible"`
}

// ErrorValidacion representa una respuesta RFC 9457 (HTTP 422) con errores por campo.
// Comparte la misma estructura JSON que huma.ErrorModel para mantener consistencia
// entre las validaciones automáticas del contrato y las de esquema de formulario.
type ErrorValidacion struct {
	Type     string       `json:"type,omitempty" format:"uri" example:"about:blank" doc:"URI de referencia del tipo de problema"`
	Title    string       `json:"title" example:"Unprocessable Entity" doc:"Resumen breve del problema"`
	Status   int          `json:"status" example:"422" doc:"Código de estado HTTP"`
	Detail   string       `json:"detail" example:"Los datos de la respuesta no cumplen el esquema del formulario." doc:"Explicación legible en español de esta ocurrencia"`
	Instance string       `json:"instance,omitempty" format:"uri" doc:"URI que identifica esta ocurrencia específica"`
	Errors   []ErrorCampo `json:"errors" doc:"Listado de errores de validación por campo con puntero JSON y mensaje en español"`
}

// documentar422 reemplaza la respuesta 422 generada automáticamente por Huma
// para incluir el esquema ErrorValidacion y los ejemplos por campo visibles en /api/docs.
func documentar422(api huma.API, metodo, ruta, descripcion string, ejemplos map[string]*huma.Example) {
	item := api.OpenAPI().Paths[ruta]
	if item == nil {
		return
	}
	var op *huma.Operation
	switch metodo {
	case http.MethodGet:
		op = item.Get
	case http.MethodPost:
		op = item.Post
	case http.MethodPut:
		op = item.Put
	case http.MethodPatch:
		op = item.Patch
	case http.MethodDelete:
		op = item.Delete
	}
	if op == nil {
		return
	}
	if op.Responses == nil {
		op.Responses = map[string]*huma.Response{}
	}
	op.Responses["422"] = respuesta422Validacion(api, descripcion, ejemplos)
}

// respuesta422Validacion construye la documentación OpenAPI para el código HTTP 422
// con el esquema RFC 9457 y ejemplos de errores por campo visibles en /api/docs.
func respuesta422Validacion(api huma.API, descripcion string, ejemplos map[string]*huma.Example) *huma.Response {
	esquema := api.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[ErrorValidacion](), true, "ErrorValidacion")
	contenido := map[string]*huma.MediaType{
		tipoContenidoProblema: {
			Schema:   esquema,
			Examples: ejemplos,
		},
	}
	return &huma.Response{
		Description: descripcion,
		Content:     contenido,
	}
}

func ejemplosValidacionEnviar() map[string]*huma.Example {
	encuestaInvalida := ErrorValidacion{
		Type:   "about:blank",
		Title:  http.StatusText(http.StatusUnprocessableEntity),
		Status: http.StatusUnprocessableEntity,
		Detail: "Los datos de la respuesta no cumplen el esquema del formulario.",
		Errors: []ErrorCampo{
			{
				Location: "/datos/calificacion",
				Message:  "Debe ser un número entero entre 1 y 5.",
				Value:    7,
			},
			{
				Location: "/datos/correo_contacto",
				Message:  "Debe tener un formato de correo electrónico válido.",
				Value:    "correo-invalido",
			},
		},
	}
	consentimientoNoAceptado := ErrorValidacion{
		Type:   "about:blank",
		Title:  http.StatusText(http.StatusUnprocessableEntity),
		Status: http.StatusUnprocessableEntity,
		Detail: "Los datos de la respuesta no cumplen el esquema del formulario.",
		Errors: []ErrorCampo{
			{
				Location: "/datos/acepta_terminos",
				Message:  "Debe aceptar los términos para enviar el consentimiento.",
				Value:    false,
			},
		},
	}
	return map[string]*huma.Example{
		"encuesta_invalida": {
			Summary:     "Encuesta con campos inválidos",
			Description: "Ejemplo de error 422 al enviar una encuesta con calificación fuera de rango y correo mal formado.",
			Value:       encuestaInvalida,
		},
		"consentimiento_no_aceptado": {
			Summary:     "Consentimiento sin aceptación obligatoria",
			Description: "Ejemplo de error 422 al intentar enviar un consentimiento sin aceptar los términos.",
			Value:       consentimientoNoAceptado,
		},
	}
}

func ejemplosValidacionIniciar() map[string]*huma.Example {
	valor := ErrorValidacion{
		Type:   "about:blank",
		Title:  http.StatusText(http.StatusUnprocessableEntity),
		Status: http.StatusUnprocessableEntity,
		Detail: "La solicitud contiene campos inválidos.",
		Errors: []ErrorCampo{
			{
				Location: "/formulario_id",
				Message:  "Debe ser un identificador UUID válido.",
				Value:    "id-invalido",
			},
			{
				Location: "/sujeto_tipo",
				Message:  "Solo se permiten letras minúsculas, dígitos, guiones y guiones bajos (máximo 60 caracteres).",
				Value:    "Tipo Inválido!",
			},
		},
	}
	return map[string]*huma.Example{
		"identificadores_invalidos": {
			Summary:     "Campos de entrada inválidos al iniciar respuesta",
			Description: "Ejemplo de error 422 cuando el formulario o tipo de sujeto no cumplen las validaciones del contrato.",
			Value:       valor,
		},
	}
}

func ejemplosValidacionBorrador() map[string]*huma.Example {
	valor := ErrorValidacion{
		Type:   "about:blank",
		Title:  http.StatusText(http.StatusUnprocessableEntity),
		Status: http.StatusUnprocessableEntity,
		Detail: "La solicitud contiene campos inválidos.",
		Errors: []ErrorCampo{
			{
				Location: "/id",
				Message:  "Debe ser un identificador UUID válido.",
				Value:    "no-es-uuid",
			},
			{
				Location: "/datos",
				Message:  "El objeto de datos de la respuesta es obligatorio.",
			},
		},
	}
	return map[string]*huma.Example{
		"borrador_invalido": {
			Summary:     "Identificador o cuerpo inválido al guardar borrador",
			Description: "Ejemplo de error 422 cuando el parámetro id no es UUID o falta el objeto datos.",
			Value:       valor,
		},
	}
}

func ejemplosValidacionParametros() map[string]*huma.Example {
	valor := ErrorValidacion{
		Type:   "about:blank",
		Title:  http.StatusText(http.StatusUnprocessableEntity),
		Status: http.StatusUnprocessableEntity,
		Detail: "La solicitud contiene parámetros inválidos.",
		Errors: []ErrorCampo{
			{
				Location: "/estado",
				Message:  "Debe ser uno de los valores permitidos: borrador o enviada.",
				Value:    "pendiente",
			},
		},
	}
	return map[string]*huma.Example{
		"parametro_invalido": {
			Summary:     "Parámetro de consulta o ruta inválido",
			Description: "Ejemplo de error 422 cuando un filtro o identificador no cumple el formato esperado.",
			Value:       valor,
		},
	}
}

// traducirErrorServicio convierte errores del dominio/service en respuestas RFC 9457
// sin exponer trazas internas ni detalles de infraestructura (MF-41).
func traducirErrorServicio(err error) error {
	var errVal *service.ErrorValidacion
	if errors.As(err, &errVal) {
		detalles := make([]error, 0, len(errVal.Errores))
		for _, campo := range errVal.Errores {
			detalles = append(detalles, &huma.ErrorDetail{
				Location: campo.Puntero,
				Message:  campo.Mensaje,
				Value:    campo.Valor,
			})
		}
		return huma.Error422UnprocessableEntity(errVal.Detalle, detalles...)
	}

	switch {
	case errors.Is(err, service.ErrNoEncontrada):
		return huma.Error404NotFound("La respuesta solicitada no existe.")
	case errors.Is(err, service.ErrFormularioNoEncontrado):
		return huma.Error404NotFound("El formulario solicitado no existe.")
	case errors.Is(err, service.ErrVersionNoEncontrada):
		return huma.Error404NotFound("La versión solicitada no existe en este formulario.")
	case errors.Is(err, service.ErrConflictoEstado):
		return huma.Error409Conflict("La respuesta ya fue enviada y no puede modificarse.")
	case errors.Is(err, service.ErrVersionNoPublicada):
		return huma.Error409Conflict("Solo se puede responder sobre una versión publicada de un formulario activo.")
	case errors.Is(err, service.ErrRespuestaUnicaDuplicada):
		return huma.Error409Conflict("Ya existe una respuesta registrada para este usuario y sujeto en este formulario.")
	case errors.Is(err, service.ErrSinPermiso):
		return huma.Error403Forbidden("No tiene permiso para acceder a esta respuesta.")
	case errors.Is(err, context.DeadlineExceeded):
		return huma.Error503ServiceUnavailable(mensajePlazoVencido)
	default:
		// Se devuelve tal cual: Huma lo convierte en 500 con errorSinDetallesInternos,
		// que registra la causa con su request_id y responde sin ella.
		return err
	}
}
