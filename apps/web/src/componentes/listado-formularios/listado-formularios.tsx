import { useId, useState } from "react"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import type { FormularioContrato, VersionFormularioContrato } from "@/api/cliente"
import type { FiltroEstadoFormulario } from "./listado-formularios.api"
import { useListadoFormularios } from "./use-listado-formularios"

export interface ClasesListadoFormularios {
  contenedor?: string
  encabezado?: string
  filtros?: string
  tabla?: string
  botonPrimario?: string
  botonSecundario?: string
  estado?: string
  error?: string
  paginacion?: string
}

export interface TextosListadoFormularios {
  titulo?: string
  cargando?: string
  vacio?: string
  reintentar?: string
  etiquetaEstado?: string
  todosEstados?: string
  estadoActivo?: string
  estadoArchivado?: string
  marcadorBusqueda?: string
  crearFormulario?: string
  responder?: string
  editarVersion?: string
  nuevoBorrador?: string
  archivar?: string
  archivando?: string
  anterior?: string
  siguiente?: string
}

export interface PropsListadoFormularios {
  /** URL base de la API de formularios (vacío para el mismo origen vía proxy). */
  urlBase: string
  /** Permisos del usuario autenticado entregados por contexto (DAS §3). */
  permisos?: string[]
  /** Cantidad de elementos por página (por defecto 10). */
  limiteInicial?: number
  /** Filtro inicial de estado (`""`, `"activo"` o `"archivado"`). */
  estadoInicial?: FiltroEstadoFormulario
  /** Filtro opcional por categoría exacta. */
  categoria?: string
  className?: string
  clases?: ClasesListadoFormularios
  textos?: TextosListadoFormularios
  /** Callback cuando el usuario con `formularios:administrar` solicita crear un formulario. */
  alCrear?: () => void
  /** Callback al seleccionar un formulario del listado. */
  alSeleccionar?: (formulario: FormularioContrato) => void
  /** Callback cuando el usuario con `respuestas:operar` solicita responder la versión vigente. */
  alResponder?: (formulario: FormularioContrato, versionId: string) => void
  /** Callback cuando el usuario con `formularios:administrar` solicita abrir el editor de versión. */
  alEditarVersion?: (formulario: FormularioContrato, versionId: string) => void
  /** Callback al archivarse un formulario contra la API. */
  alArchivar?: (formulario: FormularioContrato) => void
  /** Callback al crearse un borrador de versión contra la API. */
  alCrearBorrador?: (
    formulario: FormularioContrato,
    version: VersionFormularioContrato,
  ) => void
}

const TEXTOS_DEFECTO: Required<TextosListadoFormularios> = {
  titulo: "Formularios",
  cargando: "Cargando formularios...",
  vacio: "No hay formularios que coincidan con los filtros seleccionados.",
  reintentar: "Reintentar",
  etiquetaEstado: "Estado",
  todosEstados: "Todos",
  estadoActivo: "Activos",
  estadoArchivado: "Archivados",
  marcadorBusqueda: "Buscar por nombre...",
  crearFormulario: "Nuevo formulario",
  responder: "Responder",
  editarVersion: "Editar versión",
  nuevoBorrador: "Nuevo borrador",
  archivar: "Archivar",
  archivando: "Archivando...",
  anterior: "Anterior",
  siguiente: "Siguiente",
}

function unirClases(...partes: Array<string | undefined>): string {
  return partes.filter(Boolean).join(" ")
}

export interface PropsVistaListadoFormularios {
  elementos: FormularioContrato[]
  total: number
  limite: number
  desplazamiento: number
  estado: FiltroEstadoFormulario
  busqueda: string
  puedeAdministrar: boolean
  puedeResponder: boolean
  cargando: boolean
  errorCarga: string | null
  errorAccion: string | null
  mensajeEstado: string | null
  archivandoId: string | null
  creandoBorradorId: string | null
  tieneAnterior: boolean
  tieneSiguiente: boolean
  cambiarEstado: (estado: FiltroEstadoFormulario) => void
  cambiarBusqueda: (busqueda: string) => void
  paginaAnterior: () => void
  paginaSiguiente: () => void
  reintentar: () => void
  archivar: (formulario: FormularioContrato) => void
  crearBorrador: (formulario: FormularioContrato) => void
  className?: string
  clases?: ClasesListadoFormularios
  textos?: TextosListadoFormularios
  alCrear?: () => void
  alSeleccionar?: (formulario: FormularioContrato) => void
  alResponder?: (formulario: FormularioContrato, versionId: string) => void
  alEditarVersion?: (formulario: FormularioContrato, versionId: string) => void
  alCrearBorrador?: (
    formulario: FormularioContrato,
    version: VersionFormularioContrato,
  ) => void
}

export function VistaListadoFormularios({
  elementos,
  total,
  limite,
  desplazamiento,
  estado,
  busqueda,
  puedeAdministrar,
  puedeResponder,
  cargando,
  errorCarga,
  errorAccion,
  mensajeEstado,
  archivandoId,
  creandoBorradorId,
  tieneAnterior,
  tieneSiguiente,
  cambiarEstado,
  cambiarBusqueda,
  paginaAnterior,
  paginaSiguiente,
  reintentar,
  archivar,
  crearBorrador,
  className,
  clases,
  textos: textosParciales,
  alCrear,
  alSeleccionar,
  alResponder,
  alEditarVersion,
  alCrearBorrador,
}: PropsVistaListadoFormularios) {
  const textos: Required<TextosListadoFormularios> = {
    ...TEXTOS_DEFECTO,
    ...textosParciales,
  }
  const idBase = useId()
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
          <h2 className="text-lg font-semibold text-texto">{textos.titulo}</h2>
          <p className="text-xs text-texto-suave">
            {total} resultado{total === 1 ? "" : "s"}
          </p>
        </div>

        {puedeAdministrar && alCrear ? (
          <button
            type="button"
            onClick={alCrear}
            className={unirClases(
              "cursor-pointer rounded-formularios bg-primario px-3 py-1.5 text-sm font-medium text-primario-contraste transition-opacity hover:opacity-90",
              clases?.botonPrimario,
            )}
          >
            {textos.crearFormulario}
          </button>
        ) : null}
      </header>

      <div className={unirClases("flex flex-wrap items-end gap-3", clases?.filtros)}>
        <label className="flex flex-col gap-1 text-xs text-texto-suave">
          <span>{textos.etiquetaEstado}</span>
          <select
            id={`${idBase}-estado`}
            aria-label={textos.etiquetaEstado}
            value={estado}
            onChange={(evento) =>
              cambiarEstado(evento.target.value as FiltroEstadoFormulario)
            }
            className="rounded-formularios border border-borde bg-fondo px-3 py-1.5 text-sm text-texto"
          >
            <option value="">{textos.todosEstados}</option>
            <option value="activo">{textos.estadoActivo}</option>
            <option value="archivado">{textos.estadoArchivado}</option>
          </select>
        </label>

        <label className="flex min-w-48 flex-1 flex-col gap-1 text-xs text-texto-suave">
          <span>Buscar</span>
          <input
            id={`${idBase}-busqueda`}
            type="search"
            value={busqueda}
            onChange={(evento) => cambiarBusqueda(evento.target.value)}
            placeholder={textos.marcadorBusqueda}
            className="rounded-formularios border border-borde bg-fondo px-3 py-1.5 text-sm text-texto placeholder:text-texto-suave"
          />
        </label>
      </div>

      {errorAccion ? (
        <p
          role="alert"
          className={unirClases(
            "rounded-formularios border border-error bg-superficie px-3 py-2 text-sm text-error",
            clases?.error,
          )}
        >
          {errorAccion}
        </p>
      ) : null}

      {mensajeEstado ? (
        <p
          role="status"
          className={unirClases(
            "rounded-formularios border border-exito bg-superficie px-3 py-2 text-sm text-exito",
            clases?.estado,
          )}
        >
          {mensajeEstado}
        </p>
      ) : null}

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
                <th className="py-2 pr-4 font-medium">Nombre</th>
                <th className="py-2 pr-4 font-medium">Categoría</th>
                <th className="py-2 pr-4 font-medium">Estado</th>
                <th className="py-2 pr-4 font-medium">Versión vigente</th>
                <th className="py-2 text-right font-medium">Acciones</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-borde">
              {elementos.map((formulario) => {
                const esActivo = formulario.estado === "activo"
                const versionVigente = formulario.version_vigente
                const archivando = archivandoId === formulario.id
                const creandoBorrador = creandoBorradorId === formulario.id

                return (
                  <tr key={formulario.id} className="align-top">
                    <td className="py-3 pr-4">
                      <button
                        type="button"
                        onClick={() => alSeleccionar?.(formulario)}
                        disabled={!alSeleccionar}
                        className="cursor-pointer text-left font-medium text-texto hover:underline disabled:cursor-default disabled:no-underline"
                      >
                        {formulario.nombre}
                      </button>
                      {formulario.descripcion ? (
                        <p className="mt-0.5 text-xs text-texto-suave">
                          {formulario.descripcion}
                        </p>
                      ) : null}
                    </td>
                    <td className="py-3 pr-4 text-texto-suave">
                      {formulario.categoria || "—"}
                    </td>
                    <td className="py-3 pr-4">
                      <span
                        className={
                          esActivo
                            ? "inline-block rounded-formularios border border-exito px-2 py-0.5 text-xs text-exito"
                            : "inline-block rounded-formularios border border-borde px-2 py-0.5 text-xs text-texto-suave"
                        }
                      >
                        {formulario.estado}
                      </span>
                    </td>
                    <td className="py-3 pr-4 text-texto-suave">
                      {versionVigente ? `v${versionVigente.numero}` : "Sin publicar"}
                    </td>
                    <td className="py-3 text-right">
                      <div className="flex flex-wrap justify-end gap-2">
                        {puedeResponder && esActivo && versionVigente && alResponder ? (
                          <button
                            type="button"
                            onClick={() => alResponder(formulario, versionVigente.id)}
                            className={unirClases(
                              "cursor-pointer rounded-formularios bg-primario px-2.5 py-1 text-xs font-medium text-primario-contraste",
                              clases?.botonPrimario,
                            )}
                          >
                            {textos.responder}
                          </button>
                        ) : null}

                        {puedeAdministrar &&
                        esActivo &&
                        versionVigente &&
                        alEditarVersion ? (
                          <button
                            type="button"
                            onClick={() => alEditarVersion(formulario, versionVigente.id)}
                            className={unirClases(
                              "cursor-pointer rounded-formularios border border-borde bg-superficie px-2.5 py-1 text-xs font-medium text-texto",
                              clases?.botonSecundario,
                            )}
                          >
                            {textos.editarVersion}
                          </button>
                        ) : null}

                        {puedeAdministrar && esActivo && alCrearBorrador ? (
                          <button
                            type="button"
                            disabled={creandoBorrador}
                            onClick={() => crearBorrador(formulario)}
                            className={unirClases(
                              "cursor-pointer rounded-formularios border border-borde bg-superficie px-2.5 py-1 text-xs font-medium text-texto disabled:opacity-60",
                              clases?.botonSecundario,
                            )}
                          >
                            {textos.nuevoBorrador}
                          </button>
                        ) : null}

                        {puedeAdministrar && esActivo ? (
                          <button
                            type="button"
                            disabled={archivando}
                            onClick={() => archivar(formulario)}
                            className={unirClases(
                              "cursor-pointer rounded-formularios border border-error px-2.5 py-1 text-xs font-medium text-error disabled:opacity-60",
                              clases?.botonSecundario,
                            )}
                          >
                            {archivando ? textos.archivando : textos.archivar}
                          </button>
                        ) : null}
                      </div>
                    </td>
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

function ListadoFormulariosInterno(props: PropsListadoFormularios) {
  const estado = useListadoFormularios({
    urlBase: props.urlBase,
    permisos: props.permisos,
    limiteInicial: props.limiteInicial,
    estadoInicial: props.estadoInicial,
    categoria: props.categoria,
    alArchivar: props.alArchivar,
    alCrearBorrador: props.alCrearBorrador,
  })

  return (
    <VistaListadoFormularios
      {...estado}
      className={props.className}
      clases={props.clases}
      textos={props.textos}
      alCrear={props.alCrear}
      alSeleccionar={props.alSeleccionar}
      alResponder={props.alResponder}
      alEditarVersion={props.alEditarVersion}
      alCrearBorrador={props.alCrearBorrador}
    />
  )
}

/**
 * Microcomponente autocontenido de listado de formularios (DAS §3, issue #15).
 * No importa otros microcomponentes ni depende de rutas o estado global.
 */
export function ListadoFormularios(props: PropsListadoFormularios) {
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
      <ListadoFormulariosInterno {...props} />
    </QueryClientProvider>
  )
}
