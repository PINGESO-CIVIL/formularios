import { http, HttpResponse, type AnyHandler } from "msw"
import type { CrearRespuestaBody, RespuestaContrato } from "@/api/cliente"
import { FORMULARIOS_SIMULADOS, VERSIONES_SIMULADAS } from "./datos-formularios"

let secuenciaRespuesta = 100

function errorProblema(status: number, title: string, detail: string) {
  return HttpResponse.json(
    {
      type: "about:blank",
      title,
      status,
      detail,
    },
    {
      status,
      headers: { "Content-Type": "application/problem+json" },
    },
  )
}

/**
 * Handlers MSW alineados con las rutas exactas de `contracts/openapi.yaml`
 * (#5 formularios/versiones y #6 respuestas) para la app de desarrollo del Hito 1.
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

    return HttpResponse.json(respuesta, { status: 201 })
  }),
]
