import { http, HttpResponse, type AnyHandler } from "msw"
import type { CrearRespuestaBody, RespuestaContrato } from "@/api/cliente"
import { VERSIONES_SIMULADAS } from "./datos-formularios"

let secuenciaRespuesta = 100

/**
 * Handlers MSW alineados con `contracts/openapi.yaml` y las rutas del catálogo
 * `docs/requerimientos.md` para la app de desarrollo local del Hito 1.
 */
export const handlers: AnyHandler[] = [
  http.get("*/healthz", () => {
    return HttpResponse.json({ status: "ok" })
  }),

  http.get("*/readyz", () => {
    return HttpResponse.json({ status: "ok", checks: { postgres: "ok" } })
  }),

  http.get("*/api/versiones/:version_id", ({ params }) => {
    const versionId = String(params.version_id ?? "")
    const version = VERSIONES_SIMULADAS[versionId]

    if (!version) {
      return HttpResponse.json(
        {
          type: "about:blank",
          title: "Not Found",
          status: 404,
          detail: "La versión de formulario solicitada no existe.",
        },
        {
          status: 404,
          headers: { "Content-Type": "application/problem+json" },
        },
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
