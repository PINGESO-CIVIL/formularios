import { useId, useState } from "react"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import type { RespuestaContrato } from "@/api/cliente"
import type { FiltroEstadoRespuesta } from "./listado-respuestas.api"
import type { AlcanceListadoRespuestas } from "./use-listado-respuestas"
import { useListadoRespuestas } from "./use-listado-respuestas"

export interface ClasesListadoRespuestas {
  contenedor?: string
  encabezado?: string
  filtros?: string
  tabla?: string
  boton?: string
  estado?: string
  error?: string
  paginacion?: string
}

export interface TextosListadoRespuestas {
  tituloPropias?: string
  tituloTodas?: string
  sinPermiso?: string
  cargando?: string
  vacio?: string
  reintentar?: string
  etiquetaEstado?: string
  todosEstados?: string
  estadoBorrador?: string
  estadoEnviada?: string
  verDetalle?: string
  anterior?: string
  siguiente?: string
}

export interface PropsListadoRespuestas {
  /** URL base de la API de formularios (vacío para el mismo origen vía proxy). */
  urlBase: string
  /** Permisos del usuario autenticado entregados por contexto (DAS §3). */
  permisos?: string[]
  /** Filtro opcional por formulario específico. */
  formularioId?: string
  /** Filtro opcional por versión específica. */
  versionId?: string
  /** Filtro opcional por tipo opaco de sujeto externo. */
  sujetoTipo?: string
  /** Filtro opcional por identificador opaco de sujeto externo. */
  sujetoId?: string
  /** Estado inicial del filtro (`""`, `"borrador"` o `"enviada"`). */
  estadoInicial?: FiltroEstadoRespuesta
  /** Cantidad de elementos por página (por defecto 10). */
  limiteInicial?: number
  className?: string
  clases?: ClasesListadoRespuestas
  textos?: TextosListadoRespuestas
  /** Callback ejecutado cuando el usuario selecciona una respuesta del listado. */
  alSeleccionar?: (respuesta: RespuestaContrato) => void
}

const TEXTOS_DEFECTO: Required<TextosListadoRespuestas> = {
  tituloPropias: "Mis respuestas",
  tituloTodas: "Todas las respuestas",
  sinPermiso:
    "No cuenta con permisos (respuestas:operar o respuestas:administrar) para consultar respuestas.",
  cargando: "Cargando respuestas...",
  vacio: "No hay respuestas registradas para los filtros seleccionados.",
  reintentar: "Reintentar",
  etiquetaEstado: "Estado",
  todosEstados: "Todas",
  estadoBorrador: "Borrador",
  estadoEnviada: "Enviada",
  verDetalle: "Ver",
  anterior: "Anterior",
  siguiente: "Siguiente",
}

function unirClases(...partes: Array<string | undefined>): string {
  return partes.filter(Boolean).join(" ")
}

function formatearFecha(iso?: string): string {
  if (!iso) {
    return "—"
  }
  const fecha = new Date(iso)
  if (Number.isNaN(fecha.getTime())) {
    return iso
  }
  return fecha.toLocaleString("es-CL")
}

export interface PropsVistaListadoRespuestas {
  alcance: Exclude<AlcanceListadoRespuestas, "sin_permiso">
  elementos: RespuestaContrato[]
  total: number
  limite: number
  desplazamiento: number
  estado: FiltroEstadoRespuesta
  cargando: boolean
  errorCarga: string | null
  tieneAnterior: boolean
  tieneSiguiente: boolean
  cambiarEstado: (estado: FiltroEstadoRespuesta) => void
  paginaAnterior: () => void
  paginaSiguiente: () => void
  reintentar: () => void
  className?: string
  clases?: ClasesListadoRespuestas
  textos?: TextosListadoRespuestas
  alSeleccionar?: (respuesta: RespuestaContrato) => void
}

export function VistaListadoRespuestas({
  alcance,
  elementos,
  total,
  limite,
  desplazamiento,
  estado,
  cargando,
  errorCarga,
  tieneAnterior,
  tieneSiguiente,
  cambiarEstado,
  paginaAnterior,
  paginaSiguiente,
  reintentar,
  className,
  clases,
  textos: textosParciales,
  alSeleccionar,
}: PropsVistaListadoRespuestas) {
  const textos: Required<TextosListadoRespuestas> = {
    ...TEXTOS_DEFECTO,
    ...textosParciales,
  }
  const idBase = useId()
  const esVistaTodas = alcance === "todas"
  const inicioRango = total === 0 ? 0 : desplazamiento + 1
  const finRango = Math.min(desplazamiento + limite, total)

  return (
    <section
      className={unirClases(
        "flex flex-col gap-4 rounded-formularios border border-borde bg-fondo p-6 font-formularios text-texto",
        className,
        clases?.contenedor,
      )}
    >
      <header
        className={unirClases(
          "flex flex-wrap items-center justify-between gap-3 border-b border-borde pb-4",
          clases?.encabezado,
        )}
      >
        <div>
          <h2 className="text-lg font-semibold text-texto">
            {esVistaTodas ? textos.tituloTodas : textos.tituloPropias}
          </h2>
          <p className="text-xs text-texto-suave">
            Alcance:{" "}
            {esVistaTodas
              ? "global (respuestas:administrar)"
              : "propias (respuestas:operar)"}{" "}
            · {total} resultado{total === 1 ? "" : "s"}
          </p>
        </div>

        <label
          className={unirClases(
            "flex items-center gap-2 text-xs text-texto-suave",
            clases?.filtros,
          )}
        >
          <span>{textos.etiquetaEstado}</span>
          <select
            id={`${idBase}-estado`}
            aria-label={textos.etiquetaEstado}
            value={estado}
            onChange={(evento) =>
              cambiarEstado(evento.target.value as FiltroEstadoRespuesta)
            }
            className="rounded-formularios border border-borde bg-fondo px-3 py-1.5 text-sm text-texto"
          >
            <option value="">{textos.todosEstados}</option>
            <option value="borrador">{textos.estadoBorrador}</option>
            <option value="enviada">{textos.estadoEnviada}</option>
          </select>
        </label>
      </header>

      {cargando ? (
        <p role="status" className="py-6 text-sm text-texto-suave">
          {textos.cargando}
        </p>
      ) : errorCarga ? (
        <div
          role="alert"
          className={unirClases(
            "flex flex-col gap-3 rounded-formularios border border-error bg-superficie p-4 text-sm text-error",
            clases?.error,
          )}
        >
          <p>{errorCarga}</p>
          <div>
            <button
              type="button"
              onClick={reintentar}
              className="cursor-pointer rounded-formularios bg-primario px-3 py-1.5 text-xs font-medium text-primario-contraste"
            >
              {textos.reintentar}
            </button>
          </div>
        </div>
      ) : elementos.length === 0 ? (
        <p className="rounded-formularios border border-borde bg-superficie p-4 text-sm text-texto-suave">
          {textos.vacio}
        </p>
      ) : (
        <div className="overflow-x-auto">
          <table
            className={unirClases(
              "w-full border-collapse text-left text-sm",
              clases?.tabla,
            )}
          >
            <thead>
              <tr className="border-b border-borde text-xs uppercase text-texto-suave">
                <th className="py-2 pr-4 font-medium">Respuesta</th>
                <th className="py-2 pr-4 font-medium">Estado</th>
                <th className="py-2 pr-4 font-medium">Sujeto</th>
                {esVistaTodas ? (
                  <th className="py-2 pr-4 font-medium">Autor (sub)</th>
                ) : null}
                <th className="py-2 pr-4 font-medium">Actualizada / Enviada</th>
                {alSeleccionar ? (
                  <th className="py-2 text-right font-medium">Acción</th>
                ) : null}
              </tr>
            </thead>
            <tbody className="divide-y divide-borde">
              {elementos.map((respuesta) => {
                const enviada = respuesta.estado === "enviada"
                return (
                  <tr key={respuesta.id} className="align-top">
                    <td className="py-3 pr-4 font-mono text-xs text-texto">
                      {respuesta.id}
                    </td>
                    <td className="py-3 pr-4">
                      <span
                        className={
                          enviada
                            ? "inline-block rounded-formularios border border-exito px-2 py-0.5 text-xs text-exito"
                            : "inline-block rounded-formularios border border-borde px-2 py-0.5 text-xs text-texto-suave"
                        }
                      >
                        {respuesta.estado}
                      </span>
                    </td>
                    <td className="py-3 pr-4 text-texto-suave">
                      {respuesta.sujeto_tipo || respuesta.sujeto_id
                        ? `${respuesta.sujeto_tipo ?? ""}${respuesta.sujeto_tipo && respuesta.sujeto_id ? ": " : ""}${respuesta.sujeto_id ?? ""}`
                        : "—"}
                    </td>
                    {esVistaTodas ? (
                      <td className="py-3 pr-4 font-mono text-xs text-texto-suave">
                        {respuesta.creado_por}
                      </td>
                    ) : null}
                    <td className="py-3 pr-4 text-xs text-texto-suave">
                      {formatearFecha(respuesta.enviada_en ?? respuesta.actualizado_en)}
                    </td>
                    {alSeleccionar ? (
                      <td className="py-3 text-right">
                        <button
                          type="button"
                          onClick={() => alSeleccionar(respuesta)}
                          className={unirClases(
                            "cursor-pointer rounded-formularios border border-borde bg-superficie px-2.5 py-1 text-xs font-medium text-texto",
                            clases?.boton,
                          )}
                        >
                          {textos.verDetalle}
                        </button>
                      </td>
                    ) : null}
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}

      <footer
        className={unirClases(
          "flex flex-wrap items-center justify-between gap-2 border-t border-borde pt-3 text-xs text-texto-suave",
          clases?.paginacion,
        )}
      >
        <span>
          Mostrando {inicioRango}–{finRango} de {total}
        </span>
        <div className="flex gap-2">
          <button
            type="button"
            disabled={!tieneAnterior}
            onClick={paginaAnterior}
            className="cursor-pointer rounded-formularios border border-borde bg-superficie px-3 py-1 font-medium text-texto disabled:cursor-not-allowed disabled:opacity-50"
          >
            {textos.anterior}
          </button>
          <button
            type="button"
            disabled={!tieneSiguiente}
            onClick={paginaSiguiente}
            className="cursor-pointer rounded-formularios border border-borde bg-superficie px-3 py-1 font-medium text-texto disabled:cursor-not-allowed disabled:opacity-50"
          >
            {textos.siguiente}
          </button>
        </div>
      </footer>
    </section>
  )
}

function ListadoRespuestasInterno(props: PropsListadoRespuestas) {
  const textos: Required<TextosListadoRespuestas> = {
    ...TEXTOS_DEFECTO,
    ...props.textos,
  }
  const estado = useListadoRespuestas({
    urlBase: props.urlBase,
    permisos: props.permisos,
    formularioId: props.formularioId,
    versionId: props.versionId,
    sujetoTipo: props.sujetoTipo,
    sujetoId: props.sujetoId,
    estadoInicial: props.estadoInicial,
    limiteInicial: props.limiteInicial,
  })

  if (estado.alcance === "sin_permiso") {
    return (
      <section
        role="alert"
        className={unirClases(
          "rounded-formularios border border-error bg-superficie p-6 font-formularios text-sm text-error",
          props.className,
          props.clases?.error,
        )}
      >
        {textos.sinPermiso}
      </section>
    )
  }

  return (
    <VistaListadoRespuestas
      {...estado}
      alcance={estado.alcance}
      className={props.className}
      clases={props.clases}
      textos={props.textos}
      alSeleccionar={props.alSeleccionar}
    />
  )
}

/**
 * Microcomponente autocontenido de listado de respuestas (propias o todas según permiso).
 * No importa otros microcomponentes ni depende de rutas o estado global (DAS §3).
 */
export function ListadoRespuestas(props: PropsListadoRespuestas) {
  const [clienteQuery] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            refetchOnWindowFocus: false,
          },
        },
      }),
  )

  return (
    <QueryClientProvider client={clienteQuery}>
      <ListadoRespuestasInterno {...props} />
    </QueryClientProvider>
  )
}
