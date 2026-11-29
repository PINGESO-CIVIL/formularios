package api

import "github.com/danielgtaylor/huma/v2"

// Valores de la extensión x-permiso del contrato (DAS §6). Toda operación declara uno:
// publico, autenticado o <recurso>:<accion>. La autorización real llega con el issue #7.
const (
	extensionPermiso              = "x-permiso"
	permisoPublico                = "publico"
	permisoAutenticado            = "autenticado"
	permisoFormulariosAdministrar = "formularios:administrar"
	permisoRespuestasOperar       = "respuestas:operar"
)

// conPermiso adjunta a la operación el permiso que exige en x-permiso.
func conPermiso(op huma.Operation, permiso string) huma.Operation {
	if op.Extensions == nil {
		op.Extensions = map[string]any{}
	}
	op.Extensions[extensionPermiso] = permiso
	return op
}
