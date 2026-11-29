import createClient from "openapi-fetch"
import type { paths as PathsGenerados } from "./schema"

/**
 * Definición de un campo en JSON Schema 2020-12 soportada por el renderizador
 * en el Hito 1 (texto, número, fecha, selección y booleano).
 */
export interface EsquemaCampoFormulario {
  type: "string" | "number" | "integer" | "boolean"
  title?: string
  description?: string
  format?: string
  enum?: string[]
  minLength?: number
  maxLength?: number
  minimum?: number
  maximum?: number
  default?: string | number | boolean
}

export interface EsquemaJsonFormulario {
  type: "object"
  title?: string
  description?: string
  required?: string[]
  properties: Record<string, EsquemaCampoFormulario>
}

export interface SeccionUiFormulario {
  titulo: string
  descripcion?: string
  campos: string[]
}

export interface EsquemaUiFormulario {
  orden?: string[]
  secciones?: SeccionUiFormulario[]
  widgets?: Record<string, string>
  etiquetas?: Record<string, string>
  ayudas?: Record<string, string>
  placeholders?: Record<string, string>
}

export interface VersionFormularioContrato {
  id: string
  formulario_id: string
  numero: number
  estado: "borrador" | "publicada"
  nombre_formulario?: string
  descripcion_formulario?: string
  esquema: EsquemaJsonFormulario
  esquema_ui: EsquemaUiFormulario
  notas?: string
  publicada_en?: string
}

export interface CrearRespuestaBody {
  formulario_id: string
  version_id: string
  sujeto_tipo?: string
  sujeto_id?: string
  datos?: Record<string, unknown>
}

export interface RespuestaContrato {
  id: string
  formulario_id: string
  version_id: string
  estado: "borrador" | "enviada"
  sujeto_tipo?: string
  sujeto_id?: string
  datos: Record<string, unknown>
  hash_contenido?: string
  creado_por: string
  creado_en: string
  actualizado_en: string
  enviada_en?: string
}

/**
 * Rutas provisionales alineadas con `docs/requerimientos.md` (RF-FOR-06 y RF-FOR-07..09).
 * TODO(integracion): reemplazar por las rutas generadas en `src/api/schema.d.ts` cuando
 * los issues #5 y #6 se integren y regeneren el contrato con `pnpm codegen`
 * (ver `docs/preguntas-abiertas.md` #15).
 */
export interface PathsPendientesContrato {
  "/api/versiones/{version_id}": {
    get: {
      parameters: {
        path: {
          version_id: string
        }
      }
      responses: {
        200: {
          content: {
            "application/json": VersionFormularioContrato
          }
        }
      }
    }
  }
  "/api/respuestas": {
    post: {
      requestBody: {
        content: {
          "application/json": CrearRespuestaBody
        }
      }
      responses: {
        201: {
          content: {
            "application/json": RespuestaContrato
          }
        }
      }
    }
  }
}

export type PathsAPI = PathsGenerados & PathsPendientesContrato

/**
 * Crea un cliente HTTP tipado con `openapi-fetch` sobre el contrato del servicio.
 * Envía cookies de sesión automáticamente (`credentials: "include"`), sin usar
 * `localStorage` ni `sessionStorage` (DAS §5).
 */
export function crearClienteAPI(urlBase: string) {
  return createClient<PathsAPI>({
    baseUrl: urlBase,
    credentials: "include",
  })
}
