import createClient from "openapi-fetch"
import type { components, paths } from "./schema"

/** Tipos generados directamente desde `contracts/openapi.yaml` vía `pnpm codegen`. */
export type PathsAPI = paths
export type FormularioContrato = components["schemas"]["FormularioDTO"]
export type VersionFormularioContrato = components["schemas"]["VersionDTO"]
export type RespuestaContrato = components["schemas"]["RespuestaDTO"]
export type ListarFormulariosSalida = components["schemas"]["ListarFormulariosOutputBody"]
export type ListarRespuestasSalida = components["schemas"]["ListarRespuestasOutputBody"]
export type EditarVersionBody = components["schemas"]["EditarVersionInputBody"]
export type CrearVersionBody = components["schemas"]["CuerpoCrearVersion"]
export type CrearRespuestaBody = components["schemas"]["IniciarRespuestaInputBody"]
export type GuardarBorradorBody = components["schemas"]["GuardarBorradorInputBody"]
export type EnviarRespuestaBody = components["schemas"]["EnviarRespuestaInputBody"]
export type ErrorCampoContrato = components["schemas"]["ErrorCampo"]
export type ErrorValidacionContrato = components["schemas"]["ErrorValidacion"]
export type ErrorModeloContrato = components["schemas"]["ErrorModel"]

/** Permisos oficiales declarados en `x-permiso` del contrato OpenAPI (DAS §6). */
export const PERMISO_FORMULARIOS_ADMINISTRAR = "formularios:administrar"
export const PERMISO_RESPUESTAS_OPERAR = "respuestas:operar"
export const PERMISO_RESPUESTAS_ADMINISTRAR = "respuestas:administrar"

/**
 * Definición de un campo en JSON Schema 2020-12 soportada por el renderizador
 * (texto, número, fecha, selección y booleano).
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

/**
 * Configuración visual por campo según `contracts/form-schema.md`.
 */
export interface ConfiguracionUiCampo {
  widget?: string
  etiqueta?: string
  ayuda?: string
  marcador?: string
}

export interface EsquemaUiFormulario {
  orden?: string[]
  secciones?: SeccionUiFormulario[]
  campos?: Record<string, ConfiguracionUiCampo>
  widgets?: Record<string, string>
  etiquetas?: Record<string, string>
  ayudas?: Record<string, string>
  placeholders?: Record<string, string>
}

/**
 * Error tipado de respuesta HTTP (RFC 9457 `application/problem+json`), incluyendo
 * los errores de validación por campo (`422`) devueltos por el servidor.
 */
export class ErrorRespuestaAPI extends Error {
  readonly estado: number
  readonly erroresPorCampo: Record<string, string>
  readonly erroresGenerales: string[]
  readonly respuestaId?: string

  constructor(opciones: {
    mensaje: string
    estado: number
    erroresPorCampo?: Record<string, string>
    erroresGenerales?: string[]
    respuestaId?: string
  }) {
    super(opciones.mensaje)
    this.name = "ErrorRespuestaAPI"
    this.estado = opciones.estado
    this.erroresPorCampo = opciones.erroresPorCampo ?? {}
    this.erroresGenerales = opciones.erroresGenerales ?? []
    this.respuestaId = opciones.respuestaId
  }
}

const CAMPOS_METADATO_SOLICITUD = new Set([
  "id",
  "formulario_id",
  "version_id",
  "sujeto_tipo",
  "sujeto_id",
  "datos",
])

function esObjeto(valor: unknown): valor is Record<string, unknown> {
  return typeof valor === "object" && valor !== null && !Array.isArray(valor)
}

function leerListaStrings(valor: unknown): string[] | undefined {
  if (!Array.isArray(valor)) {
    return undefined
  }
  return valor.filter((item): item is string => typeof item === "string")
}

function leerMapaStrings(valor: unknown): Record<string, string> | undefined {
  if (!esObjeto(valor)) {
    return undefined
  }
  const resultado: Record<string, string> = {}
  for (const [clave, item] of Object.entries(valor)) {
    if (typeof item === "string") {
      resultado[clave] = item
    }
  }
  return resultado
}

function leerCampoEsquema(valor: unknown): EsquemaCampoFormulario | null {
  if (!esObjeto(valor)) {
    return null
  }
  const tipo = valor.type
  if (
    tipo !== "string" &&
    tipo !== "number" &&
    tipo !== "integer" &&
    tipo !== "boolean"
  ) {
    return null
  }
  const campo: EsquemaCampoFormulario = { type: tipo }
  if (typeof valor.title === "string") campo.title = valor.title
  if (typeof valor.description === "string") campo.description = valor.description
  if (typeof valor.format === "string") campo.format = valor.format
  const opciones = leerListaStrings(valor.enum)
  if (opciones) campo.enum = opciones
  if (typeof valor.minLength === "number") campo.minLength = valor.minLength
  if (typeof valor.maxLength === "number") campo.maxLength = valor.maxLength
  if (typeof valor.minimum === "number") campo.minimum = valor.minimum
  if (typeof valor.maximum === "number") campo.maximum = valor.maximum
  if (
    typeof valor.default === "string" ||
    typeof valor.default === "number" ||
    typeof valor.default === "boolean"
  ) {
    campo.default = valor.default
  }
  return campo
}

function decodificarSegmentoPuntero(segmento: string): string {
  return segmento.replaceAll("~1", "/").replaceAll("~0", "~")
}

/**
 * Extrae el nombre del campo del formulario desde un puntero JSON (RFC 6901) o ruta
 * de Huma (por ejemplo `/datos/calificacion`, `body.datos.calificacion` o `/calificacion`).
 * Devuelve `null` si el error apunta al objeto completo (`/datos`) o a metadatos de la petición.
 */
export function extraerCampoDesdePuntero(puntero: string): string | null {
  const limpio = puntero.trim()
  if (!limpio) {
    return null
  }

  // El editor muestra la ruta exacta, incluidos índices y escapes RFC 6901.
  if (/^\/esquema(?:_ui)?(?:\/|$)/.test(limpio)) return limpio

  if (limpio.startsWith("/")) {
    const segmentos = limpio.slice(1).split("/").map(decodificarSegmentoPuntero)
    if (segmentos[0] === "datos") {
      return segmentos[1] && segmentos[1].length > 0 ? segmentos[1] : null
    }
    const candidato = segmentos[0]
    if (!candidato || CAMPOS_METADATO_SOLICITUD.has(candidato)) {
      return null
    }
    return candidato
  }

  if (limpio.startsWith("body.datos.")) {
    const resto = limpio.slice("body.datos.".length)
    const campo = resto.split(".")[0]?.trim()
    return campo || null
  }

  return null
}

function mensajePorDefectoSegunEstado(estado: number, respaldo: string): string {
  switch (estado) {
    case 401:
      return "Debes iniciar sesión para realizar esta acción."
    case 403:
      return "No tienes permisos suficientes para realizar esta acción."
    case 404:
      return "No se encontró el recurso solicitado."
    case 409:
      return "La respuesta ya fue enviada o la versión ya no admite cambios."
    case 422:
      return "Revisa los campos marcados con error antes de continuar."
    default:
      return respaldo
  }
}

/**
 * Convierte un cuerpo de error RFC 9457 (`ErrorValidacion` o `ErrorModel`) en un
 * `ErrorRespuestaAPI` con errores mapeados por campo del formulario.
 */
export function parsearErrorAPI(
  estado: number,
  cuerpo: unknown,
  mensajeRespaldo: string,
  respuestaId?: string,
): ErrorRespuestaAPI {
  const erroresPorCampo: Record<string, string> = {}
  const erroresGenerales: string[] = []
  let detalle = ""

  if (esObjeto(cuerpo)) {
    if (typeof cuerpo.detail === "string" && cuerpo.detail.trim().length > 0) {
      detalle = cuerpo.detail.trim()
    }
    if (Array.isArray(cuerpo.errors)) {
      for (const item of cuerpo.errors) {
        if (!esObjeto(item)) continue
        const mensaje = typeof item.message === "string" ? item.message.trim() : ""
        if (!mensaje) continue
        const ubicacion = typeof item.location === "string" ? item.location : ""
        const campo = extraerCampoDesdePuntero(ubicacion)
        if (campo) {
          erroresPorCampo[campo] = erroresPorCampo[campo]
            ? `${erroresPorCampo[campo]} ${mensaje}`
            : mensaje
        } else {
          erroresGenerales.push(mensaje)
        }
      }
    }
  }

  const mensajeFinal = detalle || mensajePorDefectoSegunEstado(estado, mensajeRespaldo)

  return new ErrorRespuestaAPI({
    mensaje: mensajeFinal,
    estado,
    erroresPorCampo,
    erroresGenerales,
    respuestaId,
  })
}

/**
 * Extrae la estructura JSON Schema soportada desde `VersionDTO.esquema`.
 */
export function leerEsquemaJson(bruto: Record<string, unknown>): EsquemaJsonFormulario {
  const properties: Record<string, EsquemaCampoFormulario> = {}
  if (esObjeto(bruto.properties)) {
    for (const [nombre, definicion] of Object.entries(bruto.properties)) {
      const campo = leerCampoEsquema(definicion)
      if (campo) {
        properties[nombre] = campo
      }
    }
  }
  return {
    type: "object",
    title: typeof bruto.title === "string" ? bruto.title : undefined,
    description: typeof bruto.description === "string" ? bruto.description : undefined,
    required: leerListaStrings(bruto.required),
    properties,
  }
}

/**
 * Extrae `esquema_ui` según `contracts/form-schema.md` desde `VersionDTO.esquema_ui`.
 */
export function leerEsquemaUi(bruto: Record<string, unknown>): EsquemaUiFormulario {
  const secciones: SeccionUiFormulario[] = []
  if (Array.isArray(bruto.secciones)) {
    for (const item of bruto.secciones) {
      if (!esObjeto(item) || typeof item.titulo !== "string") {
        continue
      }
      const campos = leerListaStrings(item.campos) ?? []
      secciones.push({
        titulo: item.titulo,
        descripcion: typeof item.descripcion === "string" ? item.descripcion : undefined,
        campos,
      })
    }
  }

  let camposUi: Record<string, ConfiguracionUiCampo> | undefined
  if (esObjeto(bruto.campos)) {
    camposUi = {}
    for (const [clave, item] of Object.entries(bruto.campos)) {
      if (!esObjeto(item)) continue
      camposUi[clave] = {
        widget: typeof item.widget === "string" ? item.widget : undefined,
        etiqueta: typeof item.etiqueta === "string" ? item.etiqueta : undefined,
        ayuda: typeof item.ayuda === "string" ? item.ayuda : undefined,
        marcador: typeof item.marcador === "string" ? item.marcador : undefined,
      }
    }
  }

  return {
    orden: leerListaStrings(bruto.orden),
    secciones: secciones.length > 0 ? secciones : undefined,
    campos: camposUi,
    widgets: leerMapaStrings(bruto.widgets),
    etiquetas: leerMapaStrings(bruto.etiquetas),
    ayudas: leerMapaStrings(bruto.ayudas),
    placeholders: leerMapaStrings(bruto.placeholders),
  }
}

/**
 * Crea un cliente HTTP tipado con `openapi-fetch` directamente sobre el contrato
 * generado por `pnpm codegen` (`src/api/schema.d.ts`).
 * Envía cookies de sesión automáticamente (`credentials: "include"`), sin usar
 * `localStorage` ni `sessionStorage` (DAS §5).
 */
export function crearClienteAPI(urlBase: string) {
  return createClient<PathsAPI>({
    baseUrl: urlBase,
    credentials: "include",
  })
}
