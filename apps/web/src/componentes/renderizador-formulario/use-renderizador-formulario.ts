import { useEffect, useMemo } from "react"
import { useMutation, useQuery } from "@tanstack/react-query"
import { useForm } from "react-hook-form"
import {
  leerEsquemaJson,
  leerEsquemaUi,
  type EsquemaCampoFormulario,
  type EsquemaJsonFormulario,
  type RespuestaContrato,
  type VersionFormularioContrato,
} from "@/api/cliente"
import {
  enviarRespuestaSimulada,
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
  alEnviar?: (datos: Record<string, unknown>, respuesta: RespuestaContrato) => void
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
 * Construye los valores por defecto del formulario a partir del esquema JSON.
 */
export function construirValoresIniciales(
  esquema: EsquemaJsonFormulario,
): Record<string, unknown> {
  const valores: Record<string, unknown> = {}
  for (const [nombre, campo] of Object.entries(esquema.properties)) {
    if (campo.default !== undefined) {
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
 * Estado y ciclo de carga/envío del microcomponente `RenderizadorFormulario`.
 */
export function useRenderizadorFormulario({
  urlBase,
  formularioId,
  versionId,
  alEnviar,
}: OpcionesUseRenderizadorFormulario) {
  const consulta = useQuery({
    queryKey: ["formularios", "version", urlBase, formularioId, versionId],
    queryFn: () => obtenerVersionFormulario(urlBase, formularioId, versionId),
    enabled: Boolean(formularioId && versionId),
    retry: false,
  })

  const version = consulta.data?.version
  const formularioMeta = consulta.data?.formulario
  const esquema = useMemo(
    () => (version ? leerEsquemaJson(version.esquema) : undefined),
    [version],
  )

  const formulario = useForm<Record<string, unknown>>({
    defaultValues: {},
  })

  const { reset, handleSubmit, control, formState } = formulario

  const mutacionEnvio = useMutation({
    mutationFn: (datos: Record<string, unknown>) => {
      if (!version || !esquema) {
        throw new Error("No hay una versión cargada para enviar.")
      }
      const normalizados = normalizarDatosEnvio(datos, esquema)
      return enviarRespuestaSimulada(urlBase, {
        formularioId: version.formulario_id,
        versionId: version.id,
        datos: normalizados,
      })
    },
    onSuccess: (respuesta, datosOriginales) => {
      if (esquema && alEnviar) {
        alEnviar(normalizarDatosEnvio(datosOriginales, esquema), respuesta)
      }
    },
  })

  const { reset: reiniciarMutacion } = mutacionEnvio

  useEffect(() => {
    if (esquema) {
      reset(construirValoresIniciales(esquema))
      reiniciarMutacion()
    }
  }, [esquema, reset, reiniciarMutacion])

  const secciones = useMemo(() => (version ? resolverSecciones(version) : []), [version])

  const manejarEnvio = handleSubmit((valores) => {
    mutacionEnvio.mutate(valores)
  })

  return {
    formulario: formularioMeta,
    version,
    secciones,
    cargando: consulta.isPending,
    errorCarga: consulta.error instanceof Error ? consulta.error.message : undefined,
    reintentar: () => {
      void consulta.refetch()
    },
    control,
    errores: formState.errors,
    enviando: mutacionEnvio.isPending,
    errorEnvio:
      mutacionEnvio.error instanceof Error ? mutacionEnvio.error.message : undefined,
    respuestaEnviada: mutacionEnvio.data,
    manejarEnvio,
  }
}
