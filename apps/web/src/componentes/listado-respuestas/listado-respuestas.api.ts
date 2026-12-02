import {
  crearClienteAPI,
  parsearErrorAPI,
  type ListarRespuestasSalida,
} from "@/api/cliente"

export type FiltroEstadoRespuesta = "" | "borrador" | "enviada"

export interface ParametrosListadoRespuestas {
  formularioId?: string
  versionId?: string
  estado?: FiltroEstadoRespuesta
  sujetoTipo?: string
  sujetoId?: string
  limite: number
  desplazamiento: number
}

/**
 * Consulta paginada de respuestas (`GET /api/respuestas`).
 * La API aplica el filtro por `sub` del JWT para `respuestas:operar` y devuelve
 * todas cuando el token incluye `respuestas:administrar`.
 * Único punto HTTP del microcomponente `listado-respuestas` (DAS §3).
 */
export async function listarRespuestasAPI(
  urlBase: string,
  parametros: ParametrosListadoRespuestas,
): Promise<ListarRespuestasSalida> {
  const cliente = crearClienteAPI(urlBase)
  const query: {
    formulario_id?: string
    version_id?: string
    estado?: "borrador" | "enviada"
    sujeto_tipo?: string
    sujeto_id?: string
    limite?: number
    desplazamiento?: number
  } = {
    limite: parametros.limite,
    desplazamiento: parametros.desplazamiento,
  }

  if (parametros.formularioId?.trim()) {
    query.formulario_id = parametros.formularioId.trim()
  }
  if (parametros.versionId?.trim()) {
    query.version_id = parametros.versionId.trim()
  }
  if (parametros.estado === "borrador" || parametros.estado === "enviada") {
    query.estado = parametros.estado
  }
  if (parametros.sujetoTipo?.trim()) {
    query.sujeto_tipo = parametros.sujetoTipo.trim()
  }
  if (parametros.sujetoId?.trim()) {
    query.sujeto_id = parametros.sujetoId.trim()
  }

  const { data, error, response } = await cliente.GET("/api/respuestas", {
    params: { query },
  })

  if (error || !data) {
    throw parsearErrorAPI(
      response?.status ?? 500,
      error,
      "No se pudo cargar el listado de respuestas.",
    )
  }

  return data
}
