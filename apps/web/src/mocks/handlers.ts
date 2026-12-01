import { http, HttpResponse, type AnyHandler } from "msw"
import {
  leerEsquemaJson,
  type CrearRespuestaBody,
  type EnviarRespuestaBody,
  type ErrorCampoContrato,
  type GuardarBorradorBody,
  type RespuestaContrato,
} from "@/api/cliente"
import { FORMULARIOS_SIMULADOS, VERSIONES_SIMULADAS } from "./datos-formularios"

let secuenciaRespuesta = 100
const respuestasEnMemoria = new Map<string, RespuestaContrato>()

export function reiniciarRespuestasSimuladas() {
  secuenciaRespuesta = 100
  respuestasEnMemoria.clear()
}

function errorProblema(
  status: number,
  title: string,
  detail: string,
  errors?: ErrorCampoContrato[],
) {
  return HttpResponse.json(
    {
      type: "about:blank",
      title,
      status,
      detail,
      ...(errors ? { errors } : {}),
    },
    {
      status,
      headers: { "Content-Type": "application/problem+json" },
    },
  )
}

function validarDatosContraVersion(
  versionId: string,
  datos: Record<string, unknown>,
): ErrorCampoContrato[] {
  const version = VERSIONES_SIMULADAS[versionId]
  if (!version) {
    return []
  }
  const esquema = leerEsquemaJson(version.esquema)
  const errores: ErrorCampoContrato[] = []

  for (const requerido of esquema.required ?? []) {
    const valor = datos[requerido]
    if (valor === undefined || valor === null || valor === "") {
      errores.push({
        location: `/datos/${requerido}`,
        message: "Este campo es obligatorio.",
      })
    }
  }

  for (const [clave, campo] of Object.entries(esquema.properties)) {
    const valor = datos[clave]
    if (valor === undefined || valor === null || valor === "") {
      continue
    }

    if (campo.type === "integer" || campo.type === "number") {
      if (
        typeof valor !== "number" ||
        Number.isNaN(valor) ||
        (campo.type === "integer" && !Number.isInteger(valor))
      ) {
        errores.push({
          location: `/datos/${clave}`,
          message: "Debe ser un número válido.",
          value: valor,
        })
        continue
      }
      if (
        (campo.minimum !== undefined && valor < campo.minimum) ||
        (campo.maximum !== undefined && valor > campo.maximum)
      ) {
        errores.push({
          location: `/datos/${clave}`,
          message: `Debe estar entre ${campo.minimum ?? "-∞"} y ${campo.maximum ?? "∞"}.`,
          value: valor,
        })
      }
    }

    if (campo.type === "string" && typeof valor === "string") {
      if (campo.enum && campo.enum.length > 0 && !campo.enum.includes(valor)) {
        errores.push({
          location: `/datos/${clave}`,
          message: "Debe seleccionar una opción válida.",
          value: valor,
        })
      }
      if (campo.format === "email" && (!valor.includes("@") || valor.includes(" "))) {
        errores.push({
          location: `/datos/${clave}`,
          message: "Debe tener un formato de correo electrónico válido.",
          value: valor,
        })
      }
    }

    if (clave === "acepta_terminos" && valor !== true) {
      errores.push({
        location: "/datos/acepta_terminos",
        message: "Debe aceptar los términos para enviar el consentimiento.",
        value: valor,
      })
    }
  }

  if (Object.keys(datos).length === 0 && errores.length === 0) {
    errores.push({
      location: "/datos",
      message: "Debe incluir al menos un campo respondido antes de enviar.",
    })
  }

  return errores
}

/**
 * Handlers MSW alineados con las rutas exactas de `contracts/openapi.yaml`
 * (#5 formularios/versiones y #6 respuestas, incluyendo borrador, envío y 422 por campo).
 */
export const handlers: AnyHandler[] = [
  http.get("*/healthz", () => {
    return HttpResponse.json({ status: "ok" })
  }),

  http.get("*/readyz", () => {
    return HttpResponse.json({ status: "ok", checks: { postgres: "ok" } })
  }),

  http.get("*/api/formularios", () => {
    const elementos = Object.values(FORMULARIOS_SIMULADOS)
    return HttpResponse.json({
      elementos,
      total: elementos.length,
      limite: 20,
      desplazamiento: 0,
    })
  }),

  http.get("*/api/formularios/:id", ({ params }) => {
    const id = String(params.id ?? "")
    const formulario = FORMULARIOS_SIMULADOS[id]
    if (!formulario) {
      return errorProblema(404, "Not Found", "El formulario solicitado no existe.")
    }
    return HttpResponse.json(formulario)
  }),

  http.get("*/api/formularios/:id/versiones", ({ params }) => {
    const formularioId = String(params.id ?? "")
    if (!FORMULARIOS_SIMULADOS[formularioId]) {
      return errorProblema(404, "Not Found", "El formulario solicitado no existe.")
    }
    const elementos = Object.values(VERSIONES_SIMULADAS).filter(
      (v) => v.formulario_id === formularioId,
    )
    return HttpResponse.json({
      elementos,
      total: elementos.length,
      limite: 20,
      desplazamiento: 0,
    })
  }),

  http.get("*/api/formularios/:id/versiones/:version_id", ({ params }) => {
    const formularioId = String(params.id ?? "")
    const versionId = String(params.version_id ?? "")
    const version = VERSIONES_SIMULADAS[versionId]

    if (!version || version.formulario_id !== formularioId) {
      return errorProblema(
        404,
        "Not Found",
        "La versión de formulario solicitada no existe.",
      )
    }

    return HttpResponse.json(version)
  }),

  http.post("*/api/respuestas", async ({ request }) => {
    const cuerpo = (await request.json()) as CrearRespuestaBody
    secuenciaRespuesta += 1
    const sufijo = String(secuenciaRespuesta).padStart(12, "0")
    const instante = new Date().toISOString()

    const respuesta: RespuestaContrato = {
      id: `30000000-0000-4000-8000-${sufijo}`,
      formulario_id: cuerpo.formulario_id,
      version_id: cuerpo.version_id,
      estado: "borrador",
      sujeto_tipo: cuerpo.sujeto_tipo,
      sujeto_id: cuerpo.sujeto_id,
      datos: cuerpo.datos ?? {},
      creado_por: "99999999-9999-4999-8999-999999999999",
      creado_en: instante,
      actualizado_en: instante,
    }

    respuestasEnMemoria.set(respuesta.id, respuesta)
    return HttpResponse.json(respuesta, { status: 201 })
  }),

  http.get("*/api/respuestas/:id", ({ params }) => {
    const id = String(params.id ?? "")
    const respuesta = respuestasEnMemoria.get(id)
    if (!respuesta) {
      return errorProblema(404, "Not Found", "La respuesta solicitada no existe.")
    }
    return HttpResponse.json(respuesta)
  }),

  http.put("*/api/respuestas/:id", async ({ params, request }) => {
    const id = String(params.id ?? "")
    const actual = respuestasEnMemoria.get(id)
    if (!actual) {
      return errorProblema(404, "Not Found", "La respuesta solicitada no existe.")
    }
    if (actual.estado === "enviada") {
      return errorProblema(
        409,
        "Conflict",
        "La respuesta ya fue enviada y no puede modificarse.",
      )
    }
    const cuerpo = (await request.json()) as GuardarBorradorBody
    const actualizada: RespuestaContrato = {
      ...actual,
      datos: cuerpo.datos ?? {},
      actualizado_en: new Date().toISOString(),
    }
    respuestasEnMemoria.set(id, actualizada)
    return HttpResponse.json(actualizada)
  }),

  http.post("*/api/respuestas/:id/enviar", async ({ params, request }) => {
    const id = String(params.id ?? "")
    const actual = respuestasEnMemoria.get(id)
    if (!actual) {
      return errorProblema(404, "Not Found", "La respuesta solicitada no existe.")
    }
    if (actual.estado === "enviada") {
      return errorProblema(
        409,
        "Conflict",
        "La respuesta ya fue enviada y no puede modificarse.",
      )
    }

    const cuerpo = (await request.json().catch(() => ({}))) as EnviarRespuestaBody
    const datosFinales = cuerpo.datos ?? actual.datos ?? {}
    const erroresCampo = validarDatosContraVersion(actual.version_id, datosFinales)
    if (erroresCampo.length > 0) {
      return errorProblema(
        422,
        "Unprocessable Entity",
        "Los datos de la respuesta no cumplen el esquema del formulario.",
        erroresCampo,
      )
    }

    const instante = new Date().toISOString()
    const enviada: RespuestaContrato = {
      ...actual,
      datos: datosFinales,
      estado: "enviada",
      hash_contenido: "sha256:msw-demo-determinista",
      actualizado_en: instante,
      enviada_en: instante,
    }
    respuestasEnMemoria.set(id, enviada)
    return HttpResponse.json(enviada)
  }),
]
