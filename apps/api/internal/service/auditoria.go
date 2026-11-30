package service

import "context"

// Acciones y recursos que se registran en la tabla auditoria (DAS §8, RN-FOR-10).
const (
	RecursoFormulario = "formulario"
	RecursoVersion    = "version"

	AccionCrear      = "crear"
	AccionActualizar = "actualizar"
	AccionArchivar   = "archivar"
	AccionEditar     = "editar"
	AccionPublicar   = "publicar"
)

// Auditoria describe quién hizo qué sobre qué recurso. El store la escribe en la misma
// transacción que el cambio: si el cambio falla, no queda registro (MF-29). Nunca lleva
// el contenido de un formulario o de una respuesta, solo identificadores.
type Auditoria struct {
	ActorID   string
	Accion    string
	Recurso   string
	RecursoID string
	RequestID string
}

type claveRequestID struct{}

// ConRequestID guarda en el contexto el X-Request-Id de la petición, para que llegue a la
// auditoría sin que el service conozca HTTP.
func ConRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, claveRequestID{}, id)
}

// RequestIDDesdeContexto devuelve el X-Request-Id guardado con ConRequestID, o "".
func RequestIDDesdeContexto(ctx context.Context) string {
	id, _ := ctx.Value(claveRequestID{}).(string)
	return id
}

// auditoria arma el registro de una acción con el request_id del contexto.
func auditoria(ctx context.Context, actorID, accion, recurso, recursoID string) Auditoria {
	return Auditoria{
		ActorID:   actorID,
		Accion:    accion,
		Recurso:   recurso,
		RecursoID: recursoID,
		RequestID: RequestIDDesdeContexto(ctx),
	}
}
