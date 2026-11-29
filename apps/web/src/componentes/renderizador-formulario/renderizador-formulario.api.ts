import {
  crearClienteAPI,
  type FormularioContrato,
  type RespuestaContrato,
  type VersionFormularioContrato,
} from "@/api/cliente"

export interface SolicitudEnvioSimulado {
  formularioId: string
  versionId: string
  datos: Record<string, unknown>
}

export interface VersionConFormulario {
  formulario?: FormularioContrato
  version: VersionFormularioContrato
}

/**
 * Obtiene la versión publicada y los metadatos del formulario desde el contrato OpenAPI
 * (`GET /api/formularios/{id}/versiones/{version_id}` y `GET /api/formularios/{id}`).
 * Único punto del microcomponente que realiza peticiones HTTP (DAS §3).
 */
export async function obtenerVersionFormulario(
  urlBase: string,
  formularioId: string,
  versionId: string,
): Promise<VersionConFormulario> {
  const cliente = crearClienteAPI(urlBase)
  const [resVersion, resFormulario] = await Promise.all([
    cliente.GET("/api/formularios/{id}/versiones/{version_id}", {
      params: {
        path: { id: formularioId, version_id: versionId },
      },
    }),
    cliente.GET("/api/formularios/{id}", {
      params: {
        path: { id: formularioId },
      },
    }),
  ])

  if (resVersion.error || !resVersion.data) {
    throw new Error("No se pudo cargar la versión del formulario solicitada.")
  }

  return {
    formulario: resFormulario.data,
    version: resVersion.data,
  }
}

/**
 * Envía los datos recolectados al endpoint `POST /api/respuestas` del contrato
 * (en Hito 1 atendido por MSW en la app de desarrollo).
 */
export async function enviarRespuestaSimulada(
  urlBase: string,
  solicitud: SolicitudEnvioSimulado,
): Promise<RespuestaContrato> {
  const cliente = crearClienteAPI(urlBase)
  const { data, error } = await cliente.POST("/api/respuestas", {
    body: {
      formulario_id: solicitud.formularioId,
      version_id: solicitud.versionId,
      datos: solicitud.datos,
    },
  })

  if (error || !data) {
    throw new Error("No se pudo enviar la respuesta del formulario.")
  }

  return data
}
