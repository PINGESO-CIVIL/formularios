package api

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
)

const tagAuditoria = "Auditoría"

// RegistroAuditoriaDTO es una fila de la auditoría en el contrato HTTP. Solo trae
// identificadores: nunca el contenido de un formulario o de una respuesta (RN-FOR-10).
type RegistroAuditoriaDTO struct {
	ActorID    string    `json:"actor_id" format:"uuid" example:"99999999-9999-4999-8999-999999999999" doc:"Claim sub de quien hizo el cambio"`
	Accion     string    `json:"accion" example:"publicar" doc:"Acción realizada (crear, actualizar, archivar, editar, publicar, ...)"`
	Recurso    string    `json:"recurso" example:"version" doc:"Tipo de recurso afectado (formulario, version, respuesta)"`
	RecursoID  string    `json:"recurso_id" format:"uuid" example:"20000000-0000-4000-8000-000000000001" doc:"Identificador del recurso afectado"`
	RequestID  string    `json:"request_id,omitempty" example:"3cd65d8fdd868dd57338c86751ef495d" doc:"X-Request-Id de la petición que hizo el cambio"`
	OcurridoEn time.Time `json:"ocurrido_en" example:"2026-11-18T10:30:00Z" doc:"Fecha del cambio (RFC 3339)"`
}

// ListarAuditoriaInput define filtros y paginación de GET /api/auditoria (RF-FOR-13).
type ListarAuditoriaInput struct {
	Recurso        string `query:"recurso" enum:"formulario,version,respuesta" doc:"Filtra por tipo de recurso"`
	RecursoID      string `query:"recurso_id" format:"uuid" doc:"Filtra por el identificador del recurso"`
	ActorID        string `query:"actor_id" format:"uuid" doc:"Filtra por quien hizo el cambio"`
	Accion         string `query:"accion" maxLength:"40" pattern:"^[a-z_]+$" doc:"Filtra por acción"`
	Limite         int    `query:"limite" minimum:"1" maximum:"100" default:"20" doc:"Cantidad máxima de resultados por página"`
	Desplazamiento int    `query:"desplazamiento" minimum:"0" maximum:"10000" default:"0" doc:"Cantidad de registros a omitir"`
}

// ListarAuditoriaOutput envuelve un listado paginado de la auditoría.
type ListarAuditoriaOutput struct {
	Body struct {
		Elementos      []RegistroAuditoriaDTO `json:"elementos" doc:"Registros de esta página, lo más reciente primero"`
		Total          int                    `json:"total" example:"7" doc:"Cantidad total que cumple los filtros"`
		Limite         int                    `json:"limite" example:"20" doc:"Límite aplicado"`
		Desplazamiento int                    `json:"desplazamiento" example:"0" doc:"Desplazamiento aplicado"`
	}
}

// registrarConsultaAuditoria registra GET /api/auditoria (RF-FOR-13). Solo traduce
// HTTP <-> service: nunca importa ni invoca internal/store.
func registrarConsultaAuditoria(api huma.API, svc service.ServicioAuditoria) {
	huma.Register(api, conPermiso(huma.Operation{
		OperationID: "listarAuditoria",
		Method:      http.MethodGet,
		Path:        "/api/auditoria",
		Summary:     "Consulta la auditoría de cambios",
		Description: "Lista quién cambió qué y cuándo, lo más reciente primero. Solo incluye identificadores, nunca el contenido de formularios o respuestas (RF-FOR-13, RN-FOR-10).",
		Tags:        []string{tagAuditoria},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden},
	}, permisoFormulariosAdministrar), func(ctx context.Context, in *ListarAuditoriaInput) (*ListarAuditoriaOutput, error) {
		if svc == nil {
			return nil, huma.Error503ServiceUnavailable("El servicio de auditoría no está disponible.")
		}
		pagina, err := svc.Listar(ctx, service.FiltroAuditoria{
			Recurso: in.Recurso, RecursoID: in.RecursoID, ActorID: in.ActorID, Accion: in.Accion,
			Limite: in.Limite, Desplazamiento: in.Desplazamiento,
		})
		if err != nil {
			return nil, traducirErrorServicio(err)
		}
		salida := &ListarAuditoriaOutput{}
		salida.Body.Elementos = make([]RegistroAuditoriaDTO, 0, len(pagina.Elementos))
		for _, r := range pagina.Elementos {
			salida.Body.Elementos = append(salida.Body.Elementos, RegistroAuditoriaDTO{
				ActorID: r.ActorID, Accion: r.Accion, Recurso: r.Recurso, RecursoID: r.RecursoID,
				RequestID: r.RequestID, OcurridoEn: r.OcurridoEn,
			})
		}
		salida.Body.Total, salida.Body.Limite, salida.Body.Desplazamiento = pagina.Total, pagina.Limite, pagina.Desplazamiento
		return salida, nil
	})
}
