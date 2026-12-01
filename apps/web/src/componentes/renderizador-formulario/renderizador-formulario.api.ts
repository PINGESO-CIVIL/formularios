import {
  crearClienteAPI,
  parsearErrorAPI,
  type FormularioContrato,
  type RespuestaContrato,
  type VersionFormularioContrato,
} from "@/api/cliente"

export interface SolicitudGuardarBorrador {
  respuestaId?: string
  formularioId: string
  versionId: string
  sujetoTipo?: string
  sujetoId?: string
  datos: Record<string, unknown>
}

export interface SolicitudEnviarRespuesta {
  respuestaId?: string
  formularioId: string
  versionId: string
  sujetoTipo?: string
  sujetoId?: string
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
    throw parsearErrorAPI(
      resVersion.response.status,
      resVersion.error,
      "No se pudo cargar la versión del formulario solicitada.",
    )
  }

  return {
    formulario: resFormulario.data,
    version: resVersion.data,
  }
}

/**
 * Obtiene una respuesta existente por UUID (`GET /api/respuestas/{id}`),
 * útil para retomar un borrador o inspeccionar una respuesta enviada.
 */
export async function obtenerRespuesta(
  urlBase: string,
  respuestaId: string,
): Promise<RespuestaContrato> {
  const cliente = crearClienteAPI(urlBase)
  const { data, error, response } = await cliente.GET("/api/respuestas/{id}", {
    params: {
      path: { id: respuestaId },
    },
  })

  if (error || !data) {
    throw parsearErrorAPI(
      response.status,
      error,
      "No se pudo cargar la respuesta solicitada.",
    )
  }

  return data
}

/**
 * Crea un borrador (`POST /api/respuestas`) si todavía no existe uno o actualiza
 * el borrador en curso (`PUT /api/respuestas/{id}`).
 */
export async function guardarBorradorRespuesta(
  urlBase: string,
  solicitud: SolicitudGuardarBorrador,
): Promise<RespuestaContrato> {
  const cliente = crearClienteAPI(urlBase)

  if (solicitud.respuestaId) {
    const { data, error, response } = await cliente.PUT("/api/respuestas/{id}", {
      params: {
        path: { id: solicitud.respuestaId },
      },
      body: {
        datos: solicitud.datos,
      },
    })

    if (error || !data) {
      throw parsearErrorAPI(
        response.status,
        error,
        "No se pudo guardar el borrador de la respuesta.",
        solicitud.respuestaId,
      )
    }

    return data
  }

  const { data, error, response } = await cliente.POST("/api/respuestas", {
    body: {
      formulario_id: solicitud.formularioId,
      version_id: solicitud.versionId,
      sujeto_tipo: solicitud.sujetoTipo,
      sujeto_id: solicitud.sujetoId,
      datos: solicitud.datos,
    },
  })

  if (error || !data) {
    throw parsearErrorAPI(
      response.status,
      error,
      "No se pudo iniciar el borrador de la respuesta.",
    )
  }

  return data
}

/**
 * Asegura la existencia del borrador (`POST /api/respuestas` si no existe) y ejecuta
 * el envío definitivo contra `POST /api/respuestas/{id}/enviar`.
 * Si el servidor rechaza con `422`, propaga `ErrorRespuestaAPI` con los errores por campo
 * y conserva `respuestaId` para que el usuario corrija sin crear borradores duplicados.
 */
export async function enviarRespuestaDefinitiva(
  urlBase: string,
  solicitud: SolicitudEnviarRespuesta,
): Promise<RespuestaContrato> {
  const cliente = crearClienteAPI(urlBase)
  let idRespuesta = solicitud.respuestaId

  if (!idRespuesta) {
    const borrador = await guardarBorradorRespuesta(urlBase, {
      formularioId: solicitud.formularioId,
      versionId: solicitud.versionId,
      sujetoTipo: solicitud.sujetoTipo,
      sujetoId: solicitud.sujetoId,
      datos: solicitud.datos,
    })
    idRespuesta = borrador.id
  }

  const { data, error, response } = await cliente.POST("/api/respuestas/{id}/enviar", {
    params: {
      path: { id: idRespuesta },
    },
    body: {
      datos: solicitud.datos,
    },
  })

  if (error || !data) {
    throw parsearErrorAPI(
      response.status,
      error,
      "No se pudo enviar la respuesta del formulario.",
      idRespuesta,
    )
  }

  return data
}
