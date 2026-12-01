import { useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  ErrorRespuestaAPI,
  PERMISO_FORMULARIOS_ADMINISTRAR,
  PERMISO_RESPUESTAS_OPERAR,
  type FormularioContrato,
  type VersionFormularioContrato,
} from "@/api/cliente"
import {
  archivarFormularioAPI,
  crearBorradorVersionAPI,
  listarFormularios,
  type FiltroEstadoFormulario,
} from "./listado-formularios.api"

export function resolverPermisosListadoFormularios(permisos: string[]) {
  return {
    puedeAdministrar: permisos.includes(PERMISO_FORMULARIOS_ADMINISTRAR),
    puedeResponder: permisos.includes(PERMISO_RESPUESTAS_OPERAR),
  }
}

export function calcularPaginacion(
  total: number,
  limiteInicial: number,
  desplazamiento: number,
) {
  const limite = Math.max(1, Math.min(100, limiteInicial))
  const tieneAnterior = desplazamiento > 0
  const tieneSiguiente = desplazamiento + limite < total
  return {
    limite,
    tieneAnterior,
    tieneSiguiente,
    anteriorDesplazamiento: Math.max(0, desplazamiento - limite),
    siguienteDesplazamiento: tieneSiguiente ? desplazamiento + limite : desplazamiento,
  }
}

export function extraerMensajeErrorAccion(err: unknown, respaldo: string): string {
  return err instanceof ErrorRespuestaAPI || err instanceof Error ? err.message : respaldo
}

export interface OpcionesUseListadoFormularios {
  urlBase: string
  permisos?: string[]
  limiteInicial?: number
  estadoInicial?: FiltroEstadoFormulario
  categoria?: string
  alArchivar?: (formulario: FormularioContrato) => void
  alCrearBorrador?: (
    formulario: FormularioContrato,
    version: VersionFormularioContrato,
  ) => void
}

export function useListadoFormularios({
  urlBase,
  permisos = [],
  limiteInicial = 10,
  estadoInicial = "",
  categoria,
  alArchivar,
  alCrearBorrador,
}: OpcionesUseListadoFormularios) {
  const queryClient = useQueryClient()
  const [estado, setEstadoInterno] = useState<FiltroEstadoFormulario>(estadoInicial)
  const [busqueda, setBusquedaInterna] = useState("")
  const [desplazamiento, setDesplazamiento] = useState(0)
  const [errorAccion, setErrorAccion] = useState<string | null>(null)
  const [mensajeEstado, setMensajeEstado] = useState<string | null>(null)

  const { puedeAdministrar, puedeResponder } =
    resolverPermisosListadoFormularios(permisos)
  const { limite } = calcularPaginacion(0, limiteInicial, desplazamiento)

  const consulta = useQuery({
    queryKey: [
      "listado-formularios",
      urlBase,
      estado,
      categoria ?? "",
      busqueda.trim(),
      limite,
      desplazamiento,
    ],
    queryFn: () =>
      listarFormularios(urlBase, {
        estado,
        categoria,
        busqueda,
        limite,
        desplazamiento,
      }),
    retry: false,
  })

  const mutacionArchivar = useMutation({
    mutationFn: (formulario: FormularioContrato) =>
      archivarFormularioAPI(urlBase, formulario.id),
    onSuccess: async (actualizado) => {
      setErrorAccion(null)
      setMensajeEstado(`Formulario "${actualizado.nombre}" archivado correctamente.`)
      await queryClient.invalidateQueries({ queryKey: ["listado-formularios"] })
      alArchivar?.(actualizado)
    },
    onError: (err: unknown) => {
      setMensajeEstado(null)
      setErrorAccion(extraerMensajeErrorAccion(err, "No se pudo archivar el formulario."))
    },
  })

  const mutacionBorrador = useMutation({
    mutationFn: async (formulario: FormularioContrato) => {
      const version = await crearBorradorVersionAPI(urlBase, formulario.id)
      return { formulario, version }
    },
    onSuccess: async ({ formulario, version }) => {
      setErrorAccion(null)
      setMensajeEstado(
        `Borrador versión ${version.numero} creado para "${formulario.nombre}".`,
      )
      await queryClient.invalidateQueries({ queryKey: ["listado-formularios"] })
      alCrearBorrador?.(formulario, version)
    },
    onError: (err: unknown) => {
      setMensajeEstado(null)
      setErrorAccion(
        extraerMensajeErrorAccion(err, "No se pudo crear el borrador de versión."),
      )
    },
  })

  const elementos = consulta.data?.elementos ?? []
  const total = consulta.data?.total ?? 0
  const { tieneAnterior, tieneSiguiente } = calcularPaginacion(
    total,
    limite,
    desplazamiento,
  )

  function cambiarEstado(nuevoEstado: FiltroEstadoFormulario) {
    setEstadoInterno(nuevoEstado)
    setDesplazamiento(0)
  }

  function cambiarBusqueda(nuevaBusqueda: string) {
    setBusquedaInterna(nuevaBusqueda)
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
    elementos,
    total,
    limite,
    desplazamiento,
    estado,
    busqueda,
    puedeAdministrar,
    puedeResponder,
    cargando: consulta.isPending,
    errorCarga: consulta.error instanceof Error ? consulta.error.message : null,
    errorAccion,
    mensajeEstado,
    archivandoId: mutacionArchivar.isPending
      ? (mutacionArchivar.variables?.id ?? null)
      : null,
    creandoBorradorId: mutacionBorrador.isPending
      ? (mutacionBorrador.variables?.id ?? null)
      : null,
    tieneAnterior,
    tieneSiguiente,
    cambiarEstado,
    cambiarBusqueda,
    paginaAnterior,
    paginaSiguiente,
    reintentar: () => {
      void consulta.refetch()
    },
    archivar: (formulario: FormularioContrato) => {
      setErrorAccion(null)
      setMensajeEstado(null)
      mutacionArchivar.mutate(formulario)
    },
    crearBorrador: (formulario: FormularioContrato) => {
      setErrorAccion(null)
      setMensajeEstado(null)
      mutacionBorrador.mutate(formulario)
    },
  }
}
