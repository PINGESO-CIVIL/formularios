import {
  crearClienteAPI,
  type RespuestaContrato,
  type VersionFormularioContrato,
} from "@/api/cliente"

export interface SolicitudEnvioSimulado {
  formularioId: string
  versionId: string
  datos: Record<string, unknown>
}

/**
 * Obtiene la definición de una versión publicada de formulario por su UUID.
 * Único punto del microcomponente que realiza peticiones HTTP (DAS §3).
 */
export async function obtenerVersionFormulario(
  urlBase: string,
  versionId: string,
): Promise<VersionFormularioContrato> {
  const cliente = crearClienteAPI(urlBase)
  const { data, error } = await cliente.GET("/api/versiones/{version_id}", {
    params: {
      path: { version_id: versionId },
    },
  })

  if (error || !data) {
    throw new Error("No se pudo cargar la versión del formulario solicitada.")
  }

  return data
}

/**
 * Envía los datos recolectados al endpoint de respuestas (en Hito 1 atendido por MSW).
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
