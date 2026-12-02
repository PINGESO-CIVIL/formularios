import {
  crearClienteAPI,
  parsearErrorAPI,
  type EditarVersionBody,
  type FormularioContrato,
  type VersionFormularioContrato,
} from "@/api/cliente"

export interface DatosVersionEditor {
  formulario?: FormularioContrato
  version: VersionFormularioContrato
}

/**
 * Carga la versión y metadatos del formulario para el editor de versiones.
 * Único punto HTTP del microcomponente `editor-version` (DAS §3).
 */
export async function obtenerVersionParaEditar(
  urlBase: string,
  formularioId: string,
  versionId: string,
): Promise<DatosVersionEditor> {
  const cliente = crearClienteAPI(urlBase)
  const [resVersion, resFormulario] = await Promise.all([
    cliente.GET("/api/formularios/{id}/versiones/{version_id}", {
      params: { path: { id: formularioId, version_id: versionId } },
    }),
    cliente.GET("/api/formularios/{id}", {
      params: { path: { id: formularioId } },
    }),
  ])

  if (resVersion.error || !resVersion.data) {
    throw parsearErrorAPI(
      resVersion.response?.status ?? 500,
      resVersion.error,
      "No se pudo cargar la versión solicitada.",
    )
  }

  return {
    formulario: resFormulario.data,
    version: resVersion.data,
  }
}

/**
 * Reemplaza `esquema`, `esquema_ui` y `notas` de un borrador (`PUT .../versiones/{version_id}`).
 */
export async function guardarVersionBorrador(
  urlBase: string,
  formularioId: string,
  versionId: string,
  cuerpo: EditarVersionBody,
): Promise<VersionFormularioContrato> {
  const cliente = crearClienteAPI(urlBase)
  const { data, error, response } = await cliente.PUT(
    "/api/formularios/{id}/versiones/{version_id}",
    {
      params: { path: { id: formularioId, version_id: versionId } },
      body: cuerpo,
    },
  )

  if (error || !data) {
    throw parsearErrorAPI(
      response?.status ?? 500,
      error,
      "No se pudo guardar el borrador de la versión.",
    )
  }

  return data
}

/**
 * Publica la versión en borrador dejándola inmutable (`POST .../publicar`).
 */
export async function publicarVersionAPI(
  urlBase: string,
  formularioId: string,
  versionId: string,
): Promise<VersionFormularioContrato> {
  const cliente = crearClienteAPI(urlBase)
  const { data, error, response } = await cliente.POST(
    "/api/formularios/{id}/versiones/{version_id}/publicar",
    {
      params: { path: { id: formularioId, version_id: versionId } },
    },
  )

  if (error || !data) {
    throw parsearErrorAPI(
      response?.status ?? 500,
      error,
      "No se pudo publicar la versión.",
    )
  }

  return data
}
