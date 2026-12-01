package service

import (
	"context"
	"time"
)

// Acciones y recursos que se registran en la tabla auditoria (DAS §8, RN-FOR-10).
const (
	RecursoFormulario = "formulario"
	RecursoVersion    = "version"

	AccionCrear      = "crear"
	AccionActualizar = "actualizar"
	AccionArchivar   = "archivar"
	AccionEditar     = "editar"
	AccionPublicar   = "publicar"
	AccionEnviar     = "enviar"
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

// RecursoRespuesta identifica a las respuestas en la auditoría (issue #11).
const RecursoRespuesta = "respuesta"

// RegistroAuditoria es una fila de la auditoría tal como se consulta.
type RegistroAuditoria struct {
	ActorID    string
	Accion     string
	Recurso    string
	RecursoID  string
	RequestID  string
	OcurridoEn time.Time
}

// FiltroAuditoria define filtros y paginación de la consulta de auditoría (RF-FOR-13).
// Los campos vacíos no filtran.
type FiltroAuditoria struct {
	Recurso        string
	RecursoID      string
	ActorID        string
	Accion         string
	Limite         int
	Desplazamiento int
}

// PaginaAuditoria agrupa un listado paginado de registros de auditoría.
type PaginaAuditoria struct {
	Elementos      []RegistroAuditoria
	Total          int
	Limite         int
	Desplazamiento int
}

// RepositorioAuditoria es el puerto de lectura de la auditoría. La escritura no pasa por
// aquí: cada repositorio la hace dentro de la transacción de su cambio.
type RepositorioAuditoria interface {
	ListarAuditoria(ctx context.Context, filtro FiltroAuditoria) ([]RegistroAuditoria, int, error)
}

// ServicioAuditoria es el contrato que consume el handler de GET /api/auditoria.
type ServicioAuditoria interface {
	Listar(ctx context.Context, filtro FiltroAuditoria) (PaginaAuditoria, error)
}

// ConsultaAuditoria implementa ServicioAuditoria.
type ConsultaAuditoria struct {
	repo RepositorioAuditoria
}

// NuevoServicioAuditoria construye el servicio de consulta de auditoría.
func NuevoServicioAuditoria(repo RepositorioAuditoria) *ConsultaAuditoria {
	return &ConsultaAuditoria{repo: repo}
}

// Listar devuelve la auditoría filtrada, lo más reciente primero, con la misma paginación
// que el resto de los listados.
func (s *ConsultaAuditoria) Listar(ctx context.Context, filtro FiltroAuditoria) (PaginaAuditoria, error) {
	filtro.Limite, filtro.Desplazamiento = normalizarPagina(filtro.Limite, filtro.Desplazamiento)
	elementos, total, err := s.repo.ListarAuditoria(ctx, filtro)
	if err != nil {
		return PaginaAuditoria{}, err
	}
	if elementos == nil {
		elementos = []RegistroAuditoria{}
	}
	return PaginaAuditoria{
		Elementos: elementos, Total: total, Limite: filtro.Limite, Desplazamiento: filtro.Desplazamiento,
	}, nil
}
