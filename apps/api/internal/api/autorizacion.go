package api

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
)

// nombreCookieSesion es el nombre de la cookie HttpOnly emitida por usuarios-roles (PT6).
const nombreCookieSesion = "sesion"

// ErrServicioIdentidadNoDisponible indica que el verificador JWKS/identidad no pudo
// responder y el middleware debe fallar cerrado con HTTP 503 (MF-04).
var ErrServicioIdentidadNoDisponible = errors.New("servicio de identidad no disponible")

type claveIdentidad struct{}

// Identidad representa al usuario autenticado extraído del JWT de usuarios-roles (PT6).
// El servicio no es multi-tenant (ADR-0004): solo conserva sub (UsuarioID) y permisos.
type Identidad struct {
	UsuarioID string   // claim sub (UUID)
	Permisos  []string // claim permisos (<recurso>:<accion>)
}

// TienePermiso verifica por coincidencia exacta si la identidad cuenta con el permiso.
// La autorización siempre se evalúa por permiso, nunca por nombre de rol (DAS §6).
func (id Identidad) TienePermiso(permiso string) bool {
	if permiso == "" {
		return false
	}
	return slices.Contains(id.Permisos, permiso)
}

// Autenticador valida las credenciales de una petición HTTP (Authorization: Bearer o
// cookie "sesion") y devuelve la identidad del usuario.
// En Hito 1 puede omitirse (nil) para operar con datos simulados; el issue #7 inyecta
// la implementación con golang-jwt/jwt/v5 y keyfunc/v3 contra AUTH_JWKS_URL.
type Autenticador interface {
	Autenticar(ctx context.Context, r *http.Request) (Identidad, error)
}

// ConIdentidad almacena la identidad autenticada en el contexto de la petición.
func ConIdentidad(ctx context.Context, id Identidad) context.Context {
	return context.WithValue(ctx, claveIdentidad{}, id)
}

// IdentidadDesdeContexto recupera la identidad autenticada del contexto, si existe.
func IdentidadDesdeContexto(ctx context.Context) (Identidad, bool) {
	id, ok := ctx.Value(claveIdentidad{}).(Identidad)
	if !ok || strings.TrimSpace(id.UsuarioID) == "" {
		return Identidad{}, false
	}
	return id, true
}

// ExtraerTokenPeticion extrae el JWT desde la cabecera Authorization: Bearer (llamadas
// entre servicios) o, si no viene cabecera Authorization, desde la cookie HttpOnly
// "sesion" emitida por usuarios-roles (PT6). Si la cabecera Authorization viene presente
// pero malformada, devuelve vacío (fail-closed).
func ExtraerTokenPeticion(r *http.Request) string {
	if r == nil {
		return ""
	}
	if auth := strings.TrimSpace(r.Header.Get("Authorization")); auth != "" {
		partes := strings.SplitN(auth, " ", 2)
		if len(partes) != 2 || !strings.EqualFold(partes[0], "Bearer") {
			return ""
		}
		return strings.TrimSpace(partes[1])
	}
	cookie, err := r.Cookie(nombreCookieSesion)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(cookie.Value)
}

// middlewareAutorizacion exige autenticación y verifica x-permiso (y x-permiso-alternativo)
// antes de ejecutar el handler y la validación de cuerpo (DAS §6, MF-04, MF-10, MF-12).
func middlewareAutorizacion(humaAPI huma.API, auth Autenticador) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		op := ctx.Operation()
		if op == nil {
			_ = huma.WriteErr(humaAPI, ctx, http.StatusForbidden, "No tiene permisos suficientes para realizar esta operación.")
			return
		}

		permiso, _ := op.Extensions[extensionPermiso].(string)
		if permiso == permisoPublico {
			next(ctx)
			return
		}
		if permiso == "" {
			_ = huma.WriteErr(humaAPI, ctx, http.StatusForbidden, "La operación no declara permisos válidos.")
			return
		}

		req, _ := humachi.Unwrap(ctx)
		identidad, err := auth.Autenticar(ctx.Context(), req)
		if err != nil {
			if errors.Is(err, ErrServicioIdentidadNoDisponible) {
				_ = huma.WriteErr(humaAPI, ctx, http.StatusServiceUnavailable, "El servicio de identidad no está disponible temporalmente.")
				return
			}
			_ = huma.WriteErr(humaAPI, ctx, http.StatusUnauthorized, "Se requiere una sesión o token válido para acceder a este recurso.")
			return
		}
		identidad.UsuarioID = strings.TrimSpace(identidad.UsuarioID)
		if identidad.UsuarioID == "" {
			_ = huma.WriteErr(humaAPI, ctx, http.StatusUnauthorized, "Se requiere una sesión o token válido para acceder a este recurso.")
			return
		}

		if permiso != permisoAutenticado {
			alternativo, _ := op.Extensions[extensionPermisoAlternativo].(string)
			autorizado := identidad.TienePermiso(permiso) || (alternativo != "" && identidad.TienePermiso(alternativo))
			if !autorizado {
				_ = huma.WriteErr(humaAPI, ctx, http.StatusForbidden, "No tiene permisos suficientes para realizar esta operación.")
				return
			}
		}

		next(huma.WithValue(ctx, claveIdentidad{}, identidad))
	}
}
