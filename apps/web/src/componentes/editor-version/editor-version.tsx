import { useId, useState, type ReactNode } from "react"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import {
  leerEsquemaJson,
  type FormularioContrato,
  type VersionFormularioContrato,
} from "@/api/cliente"
import { useEditorVersion } from "./use-editor-version"

export interface ClasesEditorVersion {
  contenedor?: string
  encabezado?: string
  panelEditor?: string
  panelVistaPrevia?: string
  areaTexto?: string
  botonPrimario?: string
  botonSecundario?: string
  estado?: string
  error?: string
}

export interface TextosEditorVersion {
  cargando?: string
  reintentar?: string
  etiquetaEsquema?: string
  etiquetaEsquemaUi?: string
  etiquetaNotas?: string
  guardar?: string
  guardando?: string
  publicar?: string
  publicando?: string
  tituloVistaPrevia?: string
  avisoSoloLecturaPermiso?: string
  avisoVersionPublicada?: string
  vistaPreviaInvalida?: string
}

export interface PropsVistaPreviaVersion {
  formulario?: FormularioContrato
  version: VersionFormularioContrato
  esquema: Record<string, unknown>
  esquemaUI: Record<string, unknown>
}

export interface PropsEditorVersion {
  /** URL base de la API de formularios (vacío para el mismo origen vía proxy). */
  urlBase: string
  /** Identificador UUID del formulario. */
  formularioId: string
  /** Identificador UUID de la versión a editar/inspeccionar. */
  versionId: string
  /** Permisos del usuario autenticado entregados por contexto (DAS §3). */
  permisos?: string[]
  className?: string
  clases?: ClasesEditorVersion
  textos?: TextosEditorVersion
  /**
   * Slot de vista previa inyectado por el host (por ejemplo usando `VistaPreviaFormulario`
   * del renderizador) para evitar acoplamiento o imports entre microcomponentes.
   */
  renderizarVistaPrevia?: (props: PropsVistaPreviaVersion) => ReactNode
  /** Callback ejecutado tras guardar el borrador en la API. */
  alGuardar?: (version: VersionFormularioContrato) => void
  /** Callback ejecutado tras publicar la versión en la API. */
  alPublicar?: (version: VersionFormularioContrato) => void
}

const TEXTOS_DEFECTO: Required<TextosEditorVersion> = {
  cargando: "Cargando versión para edición...",
  reintentar: "Reintentar",
  etiquetaEsquema: "Esquema JSON (JSON Schema 2020-12)",
  etiquetaEsquemaUi: "Esquema UI (presentación)",
  etiquetaNotas: "Notas de la versión",
  guardar: "Guardar borrador",
  guardando: "Guardando...",
  publicar: "Publicar versión",
  publicando: "Publicando...",
  tituloVistaPrevia: "Vista previa",
  avisoSoloLecturaPermiso:
    "Modo solo lectura: se requiere el permiso formularios:administrar para guardar o publicar.",
  avisoVersionPublicada:
    "Esta versión ya fue publicada y es inmutable; solo se permite inspeccionarla.",
  vistaPreviaInvalida: "Corrige el JSON para actualizar la vista previa del formulario.",
}

function unirClases(...partes: Array<string | undefined>): string {
  return partes.filter(Boolean).join(" ")
}

function VistaPreviaBasica({ esquema }: { esquema: Record<string, unknown> }) {
  const esquemaJson = leerEsquemaJson(esquema)
  const campos = Object.entries(esquemaJson.properties)
  const obligatorios = new Set(esquemaJson.required ?? [])

  if (campos.length === 0) {
    return (
      <p className="text-sm text-texto-suave">
        Sin campos definidos aún en <code>properties</code>.
      </p>
    )
  }

  return (
    <ul className="flex flex-col gap-2 text-sm">
      {campos.map(([nombre, definicion]) => (
        <li
          key={nombre}
          className="rounded-formularios border border-borde bg-fondo px-3 py-2"
        >
          <span className="font-medium text-texto">{definicion.title ?? nombre}</span>
          {obligatorios.has(nombre) ? <span className="ml-1 text-error">*</span> : null}
          <span className="ml-2 text-xs text-texto-suave">
            ({definicion.type}
            {definicion.format ? ` · ${definicion.format}` : ""})
          </span>
        </li>
      ))}
    </ul>
  )
}

export interface PropsVistaEditorVersion {
  formulario?: FormularioContrato
  version: VersionFormularioContrato
  textoEsquema: string
  textoEsquemaUi: string
  notas: string
  esquemaActual: Record<string, unknown> | null
  esquemaUiActual: Record<string, unknown> | null
  errorJsonEsquema: string | null
  errorJsonEsquemaUi: string | null
  jsonValido: boolean
  puedeAdministrar: boolean
  esPublicada: boolean
  soloLectura: boolean
  guardando: boolean
  publicando: boolean
  errorServidor: string | null
  erroresDetalle: string[]
  mensajeEstado: string | null
  cambiarEsquema: (valor: string) => void
  cambiarEsquemaUi: (valor: string) => void
  cambiarNotas: (valor: string) => void
  guardar: () => void
  publicar: () => void
  className?: string
  clases?: ClasesEditorVersion
  textos?: TextosEditorVersion
  renderizarVistaPrevia?: (props: PropsVistaPreviaVersion) => ReactNode
}

export function VistaEditorVersion({
  formulario,
  version,
  textoEsquema,
  textoEsquemaUi,
  notas,
  esquemaActual,
  esquemaUiActual,
  errorJsonEsquema,
  errorJsonEsquemaUi,
  jsonValido,
  puedeAdministrar,
  esPublicada,
  soloLectura,
  guardando,
  publicando,
  errorServidor,
  erroresDetalle,
  mensajeEstado,
  cambiarEsquema,
  cambiarEsquemaUi,
  cambiarNotas,
  guardar,
  publicar,
  className,
  clases,
  textos: textosParciales,
  renderizarVistaPrevia,
}: PropsVistaEditorVersion) {
  const textos: Required<TextosEditorVersion> = {
    ...TEXTOS_DEFECTO,
    ...textosParciales,
  }
  const idBase = useId()

  const versionPreview: VersionFormularioContrato = {
    ...version,
    esquema: esquemaActual ?? version.esquema,
    esquema_ui: esquemaUiActual ?? version.esquema_ui,
    notas,
  }
  const ocupado = guardando || publicando
  const accionesBloqueadas = soloLectura || !jsonValido || ocupado

  return (
    <section
      className={unirClases(
        "flex flex-col gap-5 rounded-formularios border border-borde bg-fondo p-6 font-formularios text-texto",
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
            {formulario?.nombre ?? "Editor de versión"} — v{version.numero}
          </h2>
          <p className="text-xs text-texto-suave">
            Estado: <strong>{version.estado}</strong>
          </p>
        </div>

        <div className="flex flex-wrap gap-2">
          <button
            type="button"
            disabled={accionesBloqueadas}
            onClick={guardar}
            className={unirClases(
              "cursor-pointer rounded-formularios border border-borde bg-superficie px-3 py-1.5 text-sm font-medium text-texto disabled:cursor-not-allowed disabled:opacity-60",
              clases?.botonSecundario,
            )}
          >
            {guardando ? textos.guardando : textos.guardar}
          </button>
          <button
            type="button"
            disabled={accionesBloqueadas}
            onClick={publicar}
            className={unirClases(
              "cursor-pointer rounded-formularios bg-primario px-3 py-1.5 text-sm font-medium text-primario-contraste disabled:cursor-not-allowed disabled:opacity-60",
              clases?.botonPrimario,
            )}
          >
            {publicando ? textos.publicando : textos.publicar}
          </button>
        </div>
      </header>

      {esPublicada ? (
        <p
          role="status"
          className="rounded-formularios border border-borde bg-superficie px-3 py-2 text-xs text-texto-suave"
        >
          {textos.avisoVersionPublicada}
        </p>
      ) : !puedeAdministrar ? (
        <p
          role="status"
          className="rounded-formularios border border-borde bg-superficie px-3 py-2 text-xs text-texto-suave"
        >
          {textos.avisoSoloLecturaPermiso}
        </p>
      ) : null}

      {errorServidor ? (
        <div
          role="alert"
          className={unirClases(
            "flex flex-col gap-1 rounded-formularios border border-error bg-superficie px-3 py-2 text-sm text-error",
            clases?.error,
          )}
        >
          <p>{errorServidor}</p>
          {erroresDetalle.length > 0 ? (
            <ul className="list-disc pl-5 text-xs">
              {erroresDetalle.map((detalle) => (
                <li key={detalle}>{detalle}</li>
              ))}
            </ul>
          ) : null}
        </div>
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

      <div className="grid gap-6 lg:grid-cols-2">
        <div className={unirClases("flex flex-col gap-4", clases?.panelEditor)}>
          <label className="flex flex-col gap-1 text-sm">
            <span className="font-medium text-texto">{textos.etiquetaNotas}</span>
            <input
              id={`${idBase}-notas`}
              type="text"
              value={notas}
              disabled={soloLectura || ocupado}
              onChange={(evento) => cambiarNotas(evento.target.value)}
              maxLength={500}
              className="rounded-formularios border border-borde bg-fondo px-3 py-2 text-sm text-texto disabled:opacity-60"
            />
          </label>

          <label className="flex flex-col gap-1 text-sm">
            <span className="font-medium text-texto">{textos.etiquetaEsquema}</span>
            <textarea
              id={`${idBase}-esquema`}
              rows={12}
              value={textoEsquema}
              disabled={soloLectura || ocupado}
              aria-invalid={Boolean(errorJsonEsquema)}
              onChange={(evento) => cambiarEsquema(evento.target.value)}
              className={unirClases(
                "rounded-formularios border border-borde bg-superficie p-3 font-mono text-xs text-texto disabled:opacity-60",
                clases?.areaTexto,
              )}
            />
            {errorJsonEsquema ? (
              <span role="alert" className="text-xs text-error">
                {errorJsonEsquema}
              </span>
            ) : null}
          </label>

          <label className="flex flex-col gap-1 text-sm">
            <span className="font-medium text-texto">{textos.etiquetaEsquemaUi}</span>
            <textarea
              id={`${idBase}-esquema-ui`}
              rows={8}
              value={textoEsquemaUi}
              disabled={soloLectura || ocupado}
              aria-invalid={Boolean(errorJsonEsquemaUi)}
              onChange={(evento) => cambiarEsquemaUi(evento.target.value)}
              className={unirClases(
                "rounded-formularios border border-borde bg-superficie p-3 font-mono text-xs text-texto disabled:opacity-60",
                clases?.areaTexto,
              )}
            />
            {errorJsonEsquemaUi ? (
              <span role="alert" className="text-xs text-error">
                {errorJsonEsquemaUi}
              </span>
            ) : null}
          </label>
        </div>

        <aside
          aria-label={textos.tituloVistaPrevia}
          className={unirClases(
            "flex flex-col gap-3 rounded-formularios border border-borde bg-superficie p-4",
            clases?.panelVistaPrevia,
          )}
        >
          <h3 className="text-sm font-semibold text-texto">{textos.tituloVistaPrevia}</h3>
          {!esquemaActual || !esquemaUiActual ? (
            <p className="text-sm text-error">{textos.vistaPreviaInvalida}</p>
          ) : renderizarVistaPrevia ? (
            renderizarVistaPrevia({
              formulario,
              version: versionPreview,
              esquema: esquemaActual,
              esquemaUI: esquemaUiActual,
            })
          ) : (
            <VistaPreviaBasica esquema={esquemaActual} />
          )}
        </aside>
      </div>
    </section>
  )
}

function EditorVersionInterno({
  urlBase,
  formularioId,
  versionId,
  permisos,
  className,
  clases,
  textos: textosParciales,
  renderizarVistaPrevia,
  alGuardar,
  alPublicar,
}: PropsEditorVersion) {
  const textos: Required<TextosEditorVersion> = {
    ...TEXTOS_DEFECTO,
    ...textosParciales,
  }
  const estado = useEditorVersion({
    urlBase,
    formularioId,
    versionId,
    permisos,
    alGuardar,
    alPublicar,
  })

  if (estado.cargando) {
    return (
      <div
        role="status"
        className={unirClases(
          "rounded-formularios border border-borde bg-superficie p-6 font-formularios text-sm text-texto-suave",
          className,
          clases?.estado,
        )}
      >
        {textos.cargando}
      </div>
    )
  }

  if (estado.errorCarga || !estado.version) {
    return (
      <div
        role="alert"
        className={unirClases(
          "flex flex-col gap-3 rounded-formularios border border-error bg-superficie p-6 font-formularios text-sm text-error",
          className,
          clases?.error,
        )}
      >
        <p>{estado.errorCarga ?? "No se pudo cargar la versión."}</p>
        <div>
          <button
            type="button"
            onClick={estado.reintentar}
            className="cursor-pointer rounded-formularios bg-primario px-3 py-1.5 text-xs font-medium text-primario-contraste"
          >
            {textos.reintentar}
          </button>
        </div>
      </div>
    )
  }

  return (
    <VistaEditorVersion
      {...estado}
      version={estado.version}
      className={className}
      clases={clases}
      textos={textosParciales}
      renderizarVistaPrevia={renderizarVistaPrevia}
    />
  )
}

/**
 * Microcomponente autocontenido de edición JSON de versiones con vista previa extensible
 * por prop (`renderizarVistaPrevia`), sin importar otros microcomponentes ni depender de rutas.
 */
export function EditorVersion(props: PropsEditorVersion) {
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
      <EditorVersionInterno {...props} />
    </QueryClientProvider>
  )
}
