import { useEffect, useMemo, useState } from "react"
import { useMutation, useQuery } from "@tanstack/react-query"
import { useForm } from "react-hook-form"
import {
  ErrorRespuestaAPI,
  leerEsquemaJson,
  leerEsquemaUi,
  type EsquemaCampoFormulario,
  type EsquemaJsonFormulario,
  type RespuestaContrato,
  type VersionFormularioContrato,
} from "@/api/cliente"
import {
  enviarRespuestaDefinitiva,
  guardarBorradorRespuesta,
  obtenerRespuesta,
  obtenerVersionFormulario,
} from "./renderizador-formulario.api"

export type TipoCampoBasico = "texto" | "numero" | "fecha" | "seleccion" | "booleano"

export interface CampoResuelto {
  nombre: string
  tipo: TipoCampoBasico
  widget: string
  etiqueta: string
  descripcion?: string
  placeholder?: string
  obligatorio: boolean
  esquema: EsquemaCampoFormulario
}

export interface SeccionResuelta {
  titulo?: string
  descripcion?: string
  campos: CampoResuelto[]
}

export interface OpcionesUseRenderizadorFormulario {
  urlBase: string
  formularioId: string
  versionId: string
  respuestaId?: string
  sujetoTipo?: string
  sujetoId?: string
  alGuardarBorrador?: (
    datos: Record<string, unknown>,
    respuesta: RespuestaContrato,
  ) => void
  alEnviar?: (datos: Record<string, unknown>, respuesta: RespuestaContrato) => void
  alErrorValidacion?: (
    erroresPorCampo: Record<string, string>,
    error: ErrorRespuestaAPI,
  ) => void
}

export interface ResultadoErroresServidor {
  mensajeGeneral?: string
  erroresGenerales: string[]
  erroresAplicados: Record<string, string>
}

/**
 * Determina el tipo básico del campo a partir de su JSON Schema y del widget opcional
 * configurado en `esquema_ui` (`contracts/form-schema.md`).
 */
export function resolverTipoCampo(
  esquema: EsquemaCampoFormulario,
  widgetUi?: string,
): TipoCampoBasico {
  switch (widgetUi) {
    case "texto":
    case "area_texto":
    case "textarea":
      return "texto"
    case "numero":
    case "escala":
      return "numero"
    case "fecha":
      return "fecha"
    case "seleccion":
    case "radio":
      return "seleccion"
    case "booleano":
    case "casilla":
    case "interruptor":
      return "booleano"
    default:
      break
  }
  if (esquema.type === "boolean") {
    return "booleano"
  }
  if (esquema.type === "number" || esquema.type === "integer") {
    return "numero"
  }
  if (Array.isArray(esquema.enum) && esquema.enum.length > 0) {
    return "seleccion"
  }
  if (esquema.format === "date") {
    return "fecha"
  }
  return "texto"
}

/**
 * Construye los valores por defecto del formulario a partir del esquema JSON y,
 * opcionalmente, de los datos de un borrador existente.
 */
export function construirValoresIniciales(
  esquema: EsquemaJsonFormulario,
  datosIniciales?: Record<string, unknown>,
): Record<string, unknown> {
  const valores: Record<string, unknown> = {}
  for (const [nombre, campo] of Object.entries(esquema.properties)) {
    const valorGuardado = datosIniciales?.[nombre]
    if (valorGuardado !== undefined && valorGuardado !== null) {
      valores[nombre] = campo.type === "boolean" ? Boolean(valorGuardado) : valorGuardado
    } else if (campo.default !== undefined) {
      valores[nombre] = campo.default
    } else if (campo.type === "boolean") {
      valores[nombre] = false
    } else {
      valores[nombre] = ""
    }
  }
  return valores
}

function construirCampoResuelto(
  nombre: string,
  esquema: EsquemaJsonFormulario,
  ui: ReturnType<typeof leerEsquemaUi>,
  requeridos: Set<string>,
): CampoResuelto | null {
  const esquemaCampo = esquema.properties[nombre]
  if (!esquemaCampo) {
    return null
  }
  const configCampo = ui.campos?.[nombre]
  const widgetUi = configCampo?.widget ?? ui.widgets?.[nombre]
  const tipo = resolverTipoCampo(esquemaCampo, widgetUi)

  return {
    nombre,
    tipo,
    widget: widgetUi ?? tipo,
    etiqueta:
      configCampo?.etiqueta ?? ui.etiquetas?.[nombre] ?? esquemaCampo.title ?? nombre,
    descripcion: configCampo?.ayuda ?? ui.ayudas?.[nombre] ?? esquemaCampo.description,
    placeholder: configCampo?.marcador ?? ui.placeholders?.[nombre],
    obligatorio: requeridos.has(nombre),
    esquema: esquemaCampo,
  }
}

/**
 * Ordena y agrupa los campos del formulario según `esquema_ui.secciones` o
 * `esquema_ui.orden` (`contracts/form-schema.md`), sin perder campos de `properties`.
 */
export function resolverSecciones(version: VersionFormularioContrato): SeccionResuelta[] {
  const esquema = leerEsquemaJson(version.esquema)
  const ui = leerEsquemaUi(version.esquema_ui)
  const requeridos = new Set(esquema.required ?? [])
  const todasLasClaves = Object.keys(esquema.properties)

  if (ui.secciones && ui.secciones.length > 0) {
    const usados = new Set<string>()
    const secciones: SeccionResuelta[] = []

    for (const seccion of ui.secciones) {
      const campos: CampoResuelto[] = []
      for (const clave of seccion.campos) {
        const campo = construirCampoResuelto(clave, esquema, ui, requeridos)
        if (campo) {
          campos.push(campo)
          usados.add(clave)
        }
      }
      if (campos.length > 0) {
        secciones.push({
          titulo: seccion.titulo,
          descripcion: seccion.descripcion,
          campos,
        })
      }
    }

    const restantes = todasLasClaves
      .filter((clave) => !usados.has(clave))
      .map((clave) => construirCampoResuelto(clave, esquema, ui, requeridos))
      .filter((campo): campo is CampoResuelto => campo !== null)

    if (restantes.length > 0) {
      secciones.push({ campos: restantes })
    }
    return secciones
  }

  const orden = ui.orden ?? []
  const clavesOrdenadas = [
    ...orden.filter((clave) => clave in esquema.properties),
    ...todasLasClaves.filter((clave) => !orden.includes(clave)),
  ]
  const campos = clavesOrdenadas
    .map((clave) => construirCampoResuelto(clave, esquema, ui, requeridos))
    .filter((campo): campo is CampoResuelto => campo !== null)

  return campos.length > 0 ? [{ campos }] : []
}

/**
 * Normaliza los valores del formulario antes del envío para convertir cadenas numéricas
 * a números y omitir campos opcionales vacíos.
 */
export function normalizarDatosEnvio(
  valores: Record<string, unknown>,
  esquema: EsquemaJsonFormulario,
): Record<string, unknown> {
  const salida: Record<string, unknown> = {}
  for (const [clave, campo] of Object.entries(esquema.properties)) {
    const bruto = valores[clave]
    if (campo.type === "boolean") {
      salida[clave] = Boolean(bruto)
      continue
    }
    if (bruto === "" || bruto === undefined || bruto === null) {
      continue
    }
    if (campo.type === "number" || campo.type === "integer") {
      const numero = typeof bruto === "number" ? bruto : Number(bruto)
      if (!Number.isNaN(numero)) {
        salida[clave] = numero
      }
      continue
    }
    salida[clave] = bruto
  }
  return salida
}

/**
 * Aplica los errores 422 devueltos por el servidor a cada campo del formulario y
 * recoge cualquier error general o de un campo no visible para mostrarlo al usuario.
 */
export function aplicarErroresServidor(
  error: unknown,
  camposValidos: Set<string>,
  asignarErrorCampo: (campo: string, mensaje: string) => void,
): ResultadoErroresServidor {
  if (!(error instanceof ErrorRespuestaAPI)) {
    return {
      mensajeGeneral:
        error instanceof Error ? error.message : "Ocurrió un error inesperado.",
      erroresGenerales: [],
      erroresAplicados: {},
    }
  }

  const erroresGenerales = [...error.erroresGenerales]
  const erroresAplicados: Record<string, string> = {}

  for (const [campo, mensaje] of Object.entries(error.erroresPorCampo)) {
    if (camposValidos.has(campo)) {
      asignarErrorCampo(campo, mensaje)
      erroresAplicados[campo] = mensaje
    } else {
      erroresGenerales.push(`${campo}: ${mensaje}`)
    }
  }

  return {
    mensajeGeneral: error.message,
    erroresGenerales,
    erroresAplicados,
  }
}

/**
 * Estado y ciclo de carga, guardado de borrador y envío definitivo del microcomponente
 * `RenderizadorFormulario` contra la API real (sesión en cookie, sin storage local).
 */
export function useRenderizadorFormulario({
  urlBase,
  formularioId,
  versionId,
  respuestaId,
  sujetoTipo,
  sujetoId,
  alGuardarBorrador,
  alEnviar,
  alErrorValidacion,
}: OpcionesUseRenderizadorFormulario) {
  const [borradorId, setBorradorId] = useState<string | undefined>(respuestaId)
  const [borradorGuardado, setBorradorGuardado] = useState<
    RespuestaContrato | undefined
  >()
  const [respuestaEnviada, setRespuestaEnviada] = useState<
    RespuestaContrato | undefined
  >()
  const [errorAccion, setErrorAccion] = useState<string | undefined>()
  const [erroresGenerales, setErroresGenerales] = useState<string[]>([])

  const consultaVersion = useQuery({
    queryKey: ["formularios", "version", urlBase, formularioId, versionId],
    queryFn: () => obtenerVersionFormulario(urlBase, formularioId, versionId),
    enabled: Boolean(formularioId && versionId),
    retry: false,
  })

  const consultaRespuesta = useQuery({
    queryKey: ["formularios", "respuesta", urlBase, respuestaId],
    queryFn: () => obtenerRespuesta(urlBase, respuestaId!),
    enabled: Boolean(respuestaId),
    retry: false,
  })

  const version = consultaVersion.data?.version
  const formularioMeta = consultaVersion.data?.formulario
  const esquema = useMemo(
    () => (version ? leerEsquemaJson(version.esquema) : undefined),
    [version],
  )
  const camposValidos = useMemo(
    () => new Set(esquema ? Object.keys(esquema.properties) : []),
    [esquema],
  )

  const formulario = useForm<Record<string, unknown>>({
    defaultValues: {},
  })

  const { reset, handleSubmit, control, formState, getValues, setError, clearErrors } =
    formulario

  const procesarErrorServidor = (error: unknown) => {
    if (error instanceof ErrorRespuestaAPI && error.respuestaId) {
      setBorradorId(error.respuestaId)
    }
    const resultado = aplicarErroresServidor(error, camposValidos, (campo, mensaje) => {
      setError(campo, { type: "server", message: mensaje })
    })
    setErrorAccion(resultado.mensajeGeneral)
    setErroresGenerales(resultado.erroresGenerales)
    if (error instanceof ErrorRespuestaAPI && alErrorValidacion) {
      alErrorValidacion(resultado.erroresAplicados, error)
    }
  }

  const mutacionBorrador = useMutation({
    mutationFn: (datos: Record<string, unknown>) => {
      if (!version || !esquema) {
        throw new Error("No hay una versión cargada para guardar el borrador.")
      }
      const normalizados = normalizarDatosEnvio(datos, esquema)
      return guardarBorradorRespuesta(urlBase, {
        respuestaId: borradorId,
        formularioId: version.formulario_id,
        versionId: version.id,
        sujetoTipo,
        sujetoId,
        datos: normalizados,
      })
    },
    onMutate: () => {
      clearErrors()
      setErrorAccion(undefined)
      setErroresGenerales([])
    },
    onSuccess: (respuesta, datosOriginales) => {
      setBorradorId(respuesta.id)
      setBorradorGuardado(respuesta)
      if (esquema && alGuardarBorrador) {
        alGuardarBorrador(normalizarDatosEnvio(datosOriginales, esquema), respuesta)
      }
    },
    onError: procesarErrorServidor,
  })

  const mutacionEnvio = useMutation({
    mutationFn: (datos: Record<string, unknown>) => {
      if (!version || !esquema) {
        throw new Error("No hay una versión cargada para enviar.")
      }
      const normalizados = normalizarDatosEnvio(datos, esquema)
      return enviarRespuestaDefinitiva(urlBase, {
        respuestaId: borradorId,
        formularioId: version.formulario_id,
        versionId: version.id,
        sujetoTipo,
        sujetoId,
        datos: normalizados,
      })
    },
    onMutate: () => {
      clearErrors()
      setErrorAccion(undefined)
      setErroresGenerales([])
    },
    onSuccess: (respuesta, datosOriginales) => {
      setBorradorId(respuesta.id)
      setBorradorGuardado(undefined)
      setRespuestaEnviada(respuesta)
      if (esquema && alEnviar) {
        alEnviar(normalizarDatosEnvio(datosOriginales, esquema), respuesta)
      }
    },
    onError: procesarErrorServidor,
  })

  const { reset: reiniciarEnvio } = mutacionEnvio
  const { reset: reiniciarBorrador } = mutacionBorrador
  const respuestaInicial = consultaRespuesta.data

  useEffect(() => {
    if (!esquema) {
      return
    }
    reset(construirValoresIniciales(esquema, respuestaInicial?.datos))
    reiniciarEnvio()
    reiniciarBorrador()
    setErrorAccion(undefined)
    setErroresGenerales([])
    if (respuestaInicial) {
      setBorradorId(respuestaInicial.id)
      if (respuestaInicial.estado === "enviada") {
        setRespuestaEnviada(respuestaInicial)
        setBorradorGuardado(undefined)
      } else {
        setBorradorGuardado(respuestaInicial)
        setRespuestaEnviada(undefined)
      }
    } else {
      setBorradorId(respuestaId)
      setBorradorGuardado(undefined)
      setRespuestaEnviada(undefined)
    }
  }, [esquema, respuestaId, respuestaInicial, reset, reiniciarEnvio, reiniciarBorrador])

  const secciones = useMemo(() => (version ? resolverSecciones(version) : []), [version])

  const manejarGuardarBorrador = () => {
    mutacionBorrador.mutate(getValues())
  }

  const manejarEnvio = handleSubmit((valores) => {
    mutacionEnvio.mutate(valores)
  })

  const errorCarga =
    consultaVersion.error instanceof Error
      ? consultaVersion.error.message
      : consultaRespuesta.error instanceof Error
        ? consultaRespuesta.error.message
        : undefined

  return {
    formulario: formularioMeta,
    version,
    secciones,
    cargando:
      consultaVersion.isPending || (Boolean(respuestaId) && consultaRespuesta.isPending),
    errorCarga,
    reintentar: () => {
      void consultaVersion.refetch()
      if (respuestaId) {
        void consultaRespuesta.refetch()
      }
    },
    control,
    errores: formState.errors,
    guardandoBorrador: mutacionBorrador.isPending,
    borradorGuardado,
    enviando: mutacionEnvio.isPending,
    errorEnvio: errorAccion,
    erroresGenerales,
    respuestaEnviada,
    manejarGuardarBorrador,
    manejarEnvio,
  }
}
