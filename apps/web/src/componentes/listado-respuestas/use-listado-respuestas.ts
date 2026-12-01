import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { PERMISO_RESPUESTAS_ADMINISTRAR, PERMISO_RESPUESTAS_OPERAR } from "@/api/cliente"
import { listarRespuestasAPI, type FiltroEstadoRespuesta } from "./listado-respuestas.api"

export type AlcanceListadoRespuestas = "todas" | "propias" | "sin_permiso"

export interface OpcionesUseListadoRespuestas {
  urlBase: string
  permisos?: string[]
  formularioId?: string
  versionId?: string
  sujetoTipo?: string
  sujetoId?: string
  estadoInicial?: FiltroEstadoRespuesta
  limiteInicial?: number
}

export function determinarAlcanceRespuestas(
  permisos: string[],
): AlcanceListadoRespuestas {
  if (permisos.includes(PERMISO_RESPUESTAS_ADMINISTRAR)) {
    return "todas"
  }
  if (permisos.includes(PERMISO_RESPUESTAS_OPERAR)) {
    return "propias"
  }
  return "sin_permiso"
}

export function useListadoRespuestas({
  urlBase,
  permisos = [],
  formularioId,
  versionId,
  sujetoTipo,
  sujetoId,
  estadoInicial = "",
  limiteInicial = 10,
}: OpcionesUseListadoRespuestas) {
  const [estado, setEstadoInterno] = useState<FiltroEstadoRespuesta>(estadoInicial)
  const [desplazamiento, setDesplazamiento] = useState(0)

  const limite = Math.max(1, Math.min(100, limiteInicial))
  const alcance = determinarAlcanceRespuestas(permisos)
  const puedeConsultar = alcance !== "sin_permiso"

  const consulta = useQuery({
    queryKey: [
      "listado-respuestas",
      urlBase,
      alcance,
      formularioId ?? "",
      versionId ?? "",
      sujetoTipo ?? "",
      sujetoId ?? "",
      estado,
      limite,
      desplazamiento,
    ],
    queryFn: () =>
      listarRespuestasAPI(urlBase, {
        formularioId,
        versionId,
        sujetoTipo,
        sujetoId,
        estado,
        limite,
        desplazamiento,
      }),
    enabled: puedeConsultar,
    retry: false,
  })

  const elementos = consulta.data?.elementos ?? []
  const total = consulta.data?.total ?? 0
  const tieneAnterior = desplazamiento > 0
  const tieneSiguiente = desplazamiento + limite < total

  function cambiarEstado(nuevoEstado: FiltroEstadoRespuesta) {
    setEstadoInterno(nuevoEstado)
    setDesplazamiento(0)
  }

  function paginaAnterior() {
    setDesplazamiento((actual) => Math.max(0, actual - limite))
  }

  function paginaSiguiente() {
    if (tieneSiguiente) {
      setDesplazamiento((actual) => actual + limite)
    }
  }

  return {
    alcance,
    puedeConsultar,
    elementos,
    total,
    limite,
    desplazamiento,
    estado,
    cargando: puedeConsultar && consulta.isPending,
    errorCarga: consulta.error instanceof Error ? consulta.error.message : null,
    tieneAnterior,
    tieneSiguiente,
    cambiarEstado,
    paginaAnterior,
    paginaSiguiente,
    reintentar: () => {
      void consulta.refetch()
    },
  }
}
