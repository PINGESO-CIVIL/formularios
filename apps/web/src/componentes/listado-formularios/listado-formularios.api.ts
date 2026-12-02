import {
  crearClienteAPI,
  parsearErrorAPI,
  type FormularioContrato,
  type ListarFormulariosSalida,
  type VersionFormularioContrato,
} from "@/api/cliente"

export type FiltroEstadoFormulario = "" | "activo" | "archivado"

export interface ParametrosListadoFormularios {
  estado?: FiltroEstadoFormulario
  categoria?: string
  busqueda?: string
  limite: number
  desplazamiento: number
}

/**
 * Consulta paginada de formularios (`GET /api/formularios`).
 * Único punto HTTP del microcomponente `listado-formularios` (DAS §3).
 */
export async function listarFormularios(
  urlBase: string,
  parametros: ParametrosListadoFormularios,
): Promise<ListarFormulariosSalida> {
  const cliente = crearClienteAPI(urlBase)
  const query: {
    estado?: "activo" | "archivado"
    categoria?: string
    busqueda?: string
    limite?: number
    desplazamiento?: number
  } = {
    limite: parametros.limite,
    desplazamiento: parametros.desplazamiento,
  }
  if (parametros.estado === "activo" || parametros.estado === "archivado") {
    query.estado = parametros.estado
  }
  if (parametros.categoria?.trim()) {
    query.categoria = parametros.categoria.trim()
  }
  if (parametros.busqueda?.trim()) {
    query.busqueda = parametros.busqueda.trim()
  }

  const { data, error, response } = await cliente.GET("/api/formularios", {
    params: { query },
  })

  if (error || !data) {
    throw parsearErrorAPI(
      response?.status ?? 500,
      error,
      "No se pudo cargar el listado de formularios.",
    )
  }

  return data
}

/**
 * Archiva lógicamente un formulario activo (`POST /api/formularios/{id}/archivar`).
 */
export async function archivarFormularioAPI(
  urlBase: string,
  formularioId: string,
): Promise<FormularioContrato> {
  const cliente = crearClienteAPI(urlBase)
  const { data, error, response } = await cliente.POST("/api/formularios/{id}/archivar", {
    params: { path: { id: formularioId } },
  })

  if (error || !data) {
    throw parsearErrorAPI(
      response?.status ?? 500,
      error,
      "No se pudo archivar el formulario.",
    )
  }

  return data
}

/**
 * Crea un borrador nuevo de versión (`POST /api/formularios/{id}/versiones`).
 */
export async function crearBorradorVersionAPI(
  urlBase: string,
  formularioId: string,
): Promise<VersionFormularioContrato> {
  const cliente = crearClienteAPI(urlBase)
  const { data, error, response } = await cliente.POST(
    "/api/formularios/{id}/versiones",
    {
      params: { path: { id: formularioId } },
    },
  )

  if (error || !data) {
    throw parsearErrorAPI(
      response?.status ?? 500,
      error,
      "No se pudo crear un nuevo borrador de versión.",
    )
  }

  return data
}
