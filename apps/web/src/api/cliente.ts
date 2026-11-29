import createClient from "openapi-fetch"
import type { components, paths } from "./schema"

/** Tipos generados directamente desde `contracts/openapi.yaml` vía `pnpm codegen`. */
export type PathsAPI = paths
export type FormularioContrato = components["schemas"]["FormularioDTO"]
export type VersionFormularioContrato = components["schemas"]["VersionDTO"]
export type RespuestaContrato = components["schemas"]["RespuestaDTO"]
export type CrearRespuestaBody = components["schemas"]["IniciarRespuestaInputBody"]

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

/**
 * Extrae la estructura JSON Schema soportada en Hito 1 desde `VersionDTO.esquema`.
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
