import { useEffect, useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  ErrorRespuestaAPI,
  PERMISO_FORMULARIOS_ADMINISTRAR,
  type VersionFormularioContrato,
} from "@/api/cliente"
import {
  guardarVersionBorrador,
  obtenerVersionParaEditar,
  publicarVersionAPI,
} from "./editor-version.api"

export interface ResultadoParseoJson {
  valor: Record<string, unknown> | null
  error: string | null
}

/**
 * Parsea un texto JSON exigiendo que la raíz sea un objeto JSON plano.
 */
export function parsearObjetoJson(texto: string, etiqueta: string): ResultadoParseoJson {
  try {
    const parseado: unknown = JSON.parse(texto)
    if (typeof parseado !== "object" || parseado === null || Array.isArray(parseado)) {
      return {
        valor: null,
        error: `${etiqueta} debe ser un objeto JSON (por ejemplo, { ... }).`,
      }
    }
    return { valor: parseado as Record<string, unknown>, error: null }
  } catch {
    return {
      valor: null,
      error: `${etiqueta} no contiene JSON válido.`,
    }
  }
}

export function formatearJsonLegible(
  valor: Record<string, unknown> | null | undefined,
): string {
  return JSON.stringify(valor ?? {}, null, 2)
}

export function calcularEstadoEdicion(
  permisos: string[],
  version?: VersionFormularioContrato,
) {
  const puedeAdministrar = permisos.includes(PERMISO_FORMULARIOS_ADMINISTRAR)
  const esPublicada = version?.estado === "publicada"
  return {
    puedeAdministrar,
    esPublicada,
    soloLectura: !puedeAdministrar || esPublicada,
  }
}

export function extraerDetallesErrorEditor(
  err: unknown,
  respaldo: string,
): { mensaje: string; detalles: string[] } {
  if (err instanceof ErrorRespuestaAPI) {
    return {
      mensaje: err.message,
      detalles: [
        ...Object.entries(err.erroresPorCampo).map(([campo, msg]) => `${campo}: ${msg}`),
        ...err.erroresGenerales,
      ],
    }
  }
  return {
    mensaje: err instanceof Error ? err.message : respaldo,
    detalles: [],
  }
}

export interface ParametrosMutacionEditor {
  urlBase: string
  formularioId: string
  versionId: string
  esquema: Record<string, unknown> | null
  esquemaUi: Record<string, unknown> | null
  notas: string
  hayCambios?: boolean
}

export async function ejecutarGuardadoVersion({
  urlBase,
  formularioId,
  versionId,
  esquema,
  esquemaUi,
  notas,
}: ParametrosMutacionEditor): Promise<VersionFormularioContrato> {
  if (!esquema || !esquemaUi) {
    throw new Error("Corrige los errores de sintaxis JSON antes de guardar.")
  }
  return guardarVersionBorrador(urlBase, formularioId, versionId, {
    esquema,
    esquema_ui: esquemaUi,
    notas,
  })
}

export async function ejecutarPublicacionVersion({
  urlBase,
  formularioId,
  versionId,
  esquema,
  esquemaUi,
  notas,
  hayCambios = false,
}: ParametrosMutacionEditor): Promise<VersionFormularioContrato> {
  if (!esquema || !esquemaUi) {
    throw new Error("Corrige los errores de sintaxis JSON antes de publicar.")
  }
  if (hayCambios) {
    await guardarVersionBorrador(urlBase, formularioId, versionId, {
      esquema,
      esquema_ui: esquemaUi,
      notas,
    })
  }
  return publicarVersionAPI(urlBase, formularioId, versionId)
}

export interface OpcionesUseEditorVersion {
  urlBase: string
  formularioId: string
  versionId: string
  permisos?: string[]
  alGuardar?: (version: VersionFormularioContrato) => void
  alPublicar?: (version: VersionFormularioContrato) => void
}

export function useEditorVersion({
  urlBase,
  formularioId,
  versionId,
  permisos = [],
  alGuardar,
  alPublicar,
}: OpcionesUseEditorVersion) {
  const queryClient = useQueryClient()
  const [textoEsquema, setTextoEsquema] = useState("{}")
  const [textoEsquemaUi, setTextoEsquemaUi] = useState("{}")
  const [notas, setNotas] = useState("")
  const [hayCambios, setHayCambios] = useState(false)
  const [errorServidor, setErrorServidor] = useState<string | null>(null)
  const [erroresDetalle, setErroresDetalle] = useState<string[]>([])
  const [mensajeEstado, setMensajeEstado] = useState<string | null>(null)

  const puedeAdministrar = permisos.includes(PERMISO_FORMULARIOS_ADMINISTRAR)

  const consulta = useQuery({
    queryKey: ["editor-version", urlBase, formularioId, versionId],
    queryFn: () => obtenerVersionParaEditar(urlBase, formularioId, versionId),
    enabled: Boolean(formularioId && versionId),
    retry: false,
  })

  useEffect(() => {
    if (!consulta.data?.version) {
      return
    }
    const { version } = consulta.data
    setTextoEsquema(formatearJsonLegible(version.esquema))
    setTextoEsquemaUi(formatearJsonLegible(version.esquema_ui))
    setNotas(version.notas ?? "")
    setHayCambios(false)
    setErrorServidor(null)
    setErroresDetalle([])
  }, [consulta.data])

  useEffect(() => {
    setMensajeEstado(null)
  }, [urlBase, formularioId, versionId])

  const esquemaParseado = useMemo(
    () => parsearObjetoJson(textoEsquema, "El esquema"),
    [textoEsquema],
  )
  const esquemaUiParseado = useMemo(
    () => parsearObjetoJson(textoEsquemaUi, "El esquema UI"),
    [textoEsquemaUi],
  )

  function registrarErrorAPI(err: unknown, respaldo: string) {
    setMensajeEstado(null)
    const { mensaje, detalles } = extraerDetallesErrorEditor(err, respaldo)
    setErrorServidor(mensaje)
    setErroresDetalle(detalles)
  }

  const mutacionGuardar = useMutation({
    mutationFn: () =>
      ejecutarGuardadoVersion({
        urlBase,
        formularioId,
        versionId,
        esquema: esquemaParseado.valor,
        esquemaUi: esquemaUiParseado.valor,
        notas,
      }),
    onSuccess: (actualizada) => {
      setErrorServidor(null)
      setErroresDetalle([])
      setHayCambios(false)
      setMensajeEstado(`Borrador v${actualizada.numero} guardado correctamente.`)
      queryClient.setQueryData(
        ["editor-version", urlBase, formularioId, versionId],
        (
          anterior:
            { formulario?: unknown; version: VersionFormularioContrato } | undefined,
        ) =>
          anterior ? { ...anterior, version: actualizada } : { version: actualizada },
      )
      alGuardar?.(actualizada)
    },
    onError: (err: unknown) =>
      registrarErrorAPI(err, "No se pudo guardar el borrador de la versión."),
  })

  const mutacionPublicar = useMutation({
    mutationFn: () =>
      ejecutarPublicacionVersion({
        urlBase,
        formularioId,
        versionId,
        esquema: esquemaParseado.valor,
        esquemaUi: esquemaUiParseado.valor,
        notas,
        hayCambios,
      }),
    onSuccess: (publicada) => {
      setErrorServidor(null)
      setErroresDetalle([])
      setHayCambios(false)
      setMensajeEstado(
        `Versión v${publicada.numero} publicada correctamente. Ahora es inmutable.`,
      )
      queryClient.setQueryData(
        ["editor-version", urlBase, formularioId, versionId],
        (
          anterior:
            { formulario?: unknown; version: VersionFormularioContrato } | undefined,
        ) => (anterior ? { ...anterior, version: publicada } : { version: publicada }),
      )
      alPublicar?.(publicada)
    },
    onError: (err: unknown) => registrarErrorAPI(err, "No se pudo publicar la versión."),
  })

  const version = consulta.data?.version
  const { esPublicada, soloLectura } = calcularEstadoEdicion(permisos, version)
  const jsonValido = Boolean(esquemaParseado.valor && esquemaUiParseado.valor)

  return {
    formulario: consulta.data?.formulario,
    version,
    textoEsquema,
    textoEsquemaUi,
    notas,
    esquemaActual: esquemaParseado.valor,
    esquemaUiActual: esquemaUiParseado.valor,
    errorJsonEsquema: esquemaParseado.error,
    errorJsonEsquemaUi: esquemaUiParseado.error,
    jsonValido,
    hayCambios,
    puedeAdministrar,
    esPublicada,
    soloLectura,
    cargando: consulta.isPending,
    errorCarga: consulta.error instanceof Error ? consulta.error.message : null,
    guardando: mutacionGuardar.isPending,
    publicando: mutacionPublicar.isPending,
    errorServidor,
    erroresDetalle,
    mensajeEstado,
    cambiarEsquema: (valor: string) => {
      setTextoEsquema(valor)
      setHayCambios(true)
      setMensajeEstado(null)
    },
    cambiarEsquemaUi: (valor: string) => {
      setTextoEsquemaUi(valor)
      setHayCambios(true)
      setMensajeEstado(null)
    },
    cambiarNotas: (valor: string) => {
      setNotas(valor)
      setHayCambios(true)
      setMensajeEstado(null)
    },
    guardar: () => {
      setErrorServidor(null)
      setErroresDetalle([])
      mutacionGuardar.mutate()
    },
    publicar: () => {
      setErrorServidor(null)
      setErroresDetalle([])
      mutacionPublicar.mutate()
    },
    reintentar: () => {
      void consulta.refetch()
    },
  }
}
