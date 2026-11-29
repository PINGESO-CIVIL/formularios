package api

import "github.com/danielgtaylor/huma/v2"

// Valores de la extensión x-permiso del contrato (DAS §6). Toda operación declara uno:
// publico, autenticado o <recurso>:<accion>. Hito 1 solo documenta permisos.
const (
	extensionPermiso              = "x-permiso"
	extensionPermisoAlternativo   = "x-permiso-alternativo"
	extensionPermisoAlternativo   = "x-permiso-alternativo"
	permisoPublico                = "publico"
	permisoAutenticado            = "autenticado"
	permisoFormulariosAdministrar = "formularios:administrar"
	permisoRespuestasOperar       = "respuestas:operar"
	permisoRespuestasAdministrar  = "respuestas:administrar"
	permisoRespuestasAdministrar  = "respuestas:administrar"
)

// conPermiso adjunta a la operación el permiso que exige en x-permiso.
func conPermiso(op huma.Operation, permiso string) huma.Operation {
	if op.Extensions == nil {
		op.Extensions = map[string]any{}
	}
	op.Extensions[extensionPermiso] = permiso
	return op
}

// conPermisoLecturaRespuestas documenta la autorización para registros propios
// o, con el permiso alternativo, para registros de cualquier usuario.
func conPermisoLecturaRespuestas(op huma.Operation) huma.Operation {
	op = conPermiso(op, permisoRespuestasOperar)
	op.Extensions[extensionPermisoAlternativo] = permisoRespuestasAdministrar
	return op
}

// conPermisoLecturaRespuestas documenta la autorización para registros propios
// o, con el permiso alternativo, para registros de cualquier usuario.
func conPermisoLecturaRespuestas(op huma.Operation) huma.Operation {
	op = conPermiso(op, permisoRespuestasOperar)
	op.Extensions[extensionPermisoAlternativo] = permisoRespuestasAdministrar
	return op
}
