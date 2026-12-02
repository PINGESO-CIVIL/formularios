import { useId, useMemo, useState, type ComponentType, type FormEvent } from "react"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { Controller, useForm, type Control, type FieldErrors } from "react-hook-form"
import {
  leerEsquemaJson,
  type ErrorRespuestaAPI,
  type EsquemaCampoFormulario,
  type FormularioContrato,
  type RespuestaContrato,
  type VersionFormularioContrato,
} from "@/api/cliente"
import {
  construirValoresIniciales,
  resolverSecciones,
  useRenderizadorFormulario,
  type CampoResuelto,
  type SeccionResuelta,
} from "./use-renderizador-formulario"

export interface ClasesRenderizador {
  contenedor?: string
  encabezado?: string
  seccion?: string
  campo?: string
  etiqueta?: string
  control?: string
  ayuda?: string
  error?: string
  boton?: string
  botonSecundario?: string
  estado?: string
}

export interface TextosRenderizador {
  cargando?: string
  errorCarga?: string
  reintentar?: string
  guardarBorrador?: string
  guardandoBorrador?: string
  borradorGuardado?: string
  enviar?: string
  enviando?: string
  envioExitoso?: string
  seleccionarOpcion?: string
  campoObligatorio?: string
  versionEtiqueta?: string
}

export interface PropsWidgetCampo {
  id: string
  nombre: string
  etiqueta: string
  descripcion?: string
  placeholder?: string
  obligatorio: boolean
  deshabilitado?: boolean
  esquema: EsquemaCampoFormulario
  widget: string
  valor: unknown
  error?: string
  onChange: (valor: unknown) => void
  onBlur: () => void
  clases?: ClasesRenderizador
  textos: Required<TextosRenderizador>
}

export type RegistroWidgets = Record<string, ComponentType<PropsWidgetCampo>>

export interface PropsRenderizadorFormulario {
  /** URL base de la API de formularios (vacío para usar el mismo origen vía proxy). */
  urlBase: string
  /** Identificador UUID del formulario al que pertenece la versión. */
  formularioId: string
  /** Identificador UUID de la versión publicada a renderizar. */
  versionId: string
  /** Identificador UUID opcional de un borrador o respuesta existente a retomar. */
  respuestaId?: string
  /** Tipo opaco de entidad externa asociada a la respuesta (opcional). */
  sujetoTipo?: string
  /** Identificador opaco de entidad externa asociada a la respuesta (opcional). */
  sujetoId?: string
  /** Identificador del usuario autenticado entregado por contexto (DAS §3). */
  usuarioId?: string
  /** Permisos del usuario autenticado entregados por contexto (DAS §3). */
  permisos?: string[]
  /** Clase CSS adicional para el contenedor raíz del microcomponente. */
  className?: string
  /** Clases CSS opcionales por parte del componente. */
  clases?: ClasesRenderizador
  /** Registro extensible de widgets por tipo de campo o nombre en `esquema_ui`. */
  widgets?: RegistroWidgets
  /** Textos visibles reemplazables por props (por defecto en español). */
  textos?: TextosRenderizador
  /** Callback opcional ejecutado al guardar un borrador en el servidor. */
  alGuardarBorrador?: (
    datos: Record<string, unknown>,
    respuesta: RespuestaContrato,
  ) => void
  /** Callback opcional ejecutado al completar el envío definitivo. */
  alEnviar?: (datos: Record<string, unknown>, respuesta: RespuestaContrato) => void
  /** Callback opcional ejecutado cuando el servidor devuelve errores 422 por campo. */
  alErrorValidacion?: (
    erroresPorCampo: Record<string, string>,
    error: ErrorRespuestaAPI,
  ) => void
}

const TEXTOS_DEFECTO: Required<TextosRenderizador> = {
  cargando: "Cargando formulario...",
  errorCarga: "No se pudo cargar el formulario.",
  reintentar: "Reintentar",
  guardarBorrador: "Guardar borrador",
  guardandoBorrador: "Guardando borrador...",
  borradorGuardado: "Borrador guardado correctamente.",
  enviar: "Enviar respuesta",
  enviando: "Enviando...",
  envioExitoso: "Respuesta enviada correctamente.",
  seleccionarOpcion: "Selecciona una opción",
  campoObligatorio: "Este campo es obligatorio.",
  versionEtiqueta: "Versión",
}

function unirClases(...partes: Array<string | undefined>): string {
  return partes.filter(Boolean).join(" ")
}

function idsDescripcionCampo(
  id: string,
  tieneDescripcion: boolean,
  tieneError: boolean,
): string | undefined {
  const ids: string[] = []
  if (tieneDescripcion) {
    ids.push(`${id}-ayuda`)
  }
  if (tieneError) {
    ids.push(`${id}-error`)
  }
  return ids.length > 0 ? ids.join(" ") : undefined
}

const CLASE_CONTROL_BASE =
  "w-full rounded-formularios border border-borde bg-fondo px-3 py-2 text-texto " +
  "placeholder:text-texto-suave focus-visible:outline-2 focus-visible:outline-offset-1 " +
  "focus-visible:outline-primario disabled:cursor-not-allowed disabled:opacity-60"

function WidgetTexto({
  id,
  nombre,
  descripcion,
  placeholder,
  obligatorio,
  deshabilitado,
  esquema,
  widget,
  valor,
  error,
  onChange,
  onBlur,
  clases,
}: PropsWidgetCampo) {
  const valorCadena = typeof valor === "string" ? valor : ""
  const descritoPor = idsDescripcionCampo(id, Boolean(descripcion), Boolean(error))
  const usarAreaTexto =
    widget === "area_texto" || widget === "textarea" || (esquema.maxLength ?? 0) > 200

  if (usarAreaTexto) {
    return (
      <textarea
        id={id}
        name={nombre}
        rows={3}
        value={valorCadena}
        placeholder={placeholder}
        required={obligatorio}
        disabled={deshabilitado}
        minLength={esquema.minLength}
        maxLength={esquema.maxLength}
        aria-invalid={Boolean(error)}
        aria-describedby={descritoPor}
        onBlur={onBlur}
        onChange={(evento) => onChange(evento.target.value)}
        className={unirClases(CLASE_CONTROL_BASE, clases?.control)}
      />
    )
  }

  return (
    <input
      id={id}
      name={nombre}
      type={esquema.format === "email" ? "email" : "text"}
      value={valorCadena}
      placeholder={placeholder}
      required={obligatorio}
      disabled={deshabilitado}
      minLength={esquema.minLength}
      maxLength={esquema.maxLength}
      aria-invalid={Boolean(error)}
      aria-describedby={descritoPor}
      onBlur={onBlur}
      onChange={(evento) => onChange(evento.target.value)}
      className={unirClases(CLASE_CONTROL_BASE, clases?.control)}
    />
  )
}

function WidgetNumero({
  id,
  nombre,
  descripcion,
  placeholder,
  obligatorio,
  deshabilitado,
  esquema,
  valor,
  error,
  onChange,
  onBlur,
  clases,
}: PropsWidgetCampo) {
  const valorTexto =
    typeof valor === "number" || typeof valor === "string" ? String(valor) : ""
  const descritoPor = idsDescripcionCampo(id, Boolean(descripcion), Boolean(error))

  return (
    <input
      id={id}
      name={nombre}
      type="number"
      step={esquema.type === "integer" ? 1 : "any"}
      min={esquema.minimum}
      max={esquema.maximum}
      value={valorTexto}
      placeholder={placeholder}
      required={obligatorio}
      disabled={deshabilitado}
      aria-invalid={Boolean(error)}
      aria-describedby={descritoPor}
      onBlur={onBlur}
      onChange={(evento) => onChange(evento.target.value)}
      className={unirClases(CLASE_CONTROL_BASE, clases?.control)}
    />
  )
}

function WidgetFecha({
  id,
  nombre,
  descripcion,
  obligatorio,
  deshabilitado,
  valor,
  error,
  onChange,
  onBlur,
  clases,
}: PropsWidgetCampo) {
  const valorCadena = typeof valor === "string" ? valor : ""
  const descritoPor = idsDescripcionCampo(id, Boolean(descripcion), Boolean(error))

  return (
    <input
      id={id}
      name={nombre}
      type="date"
      value={valorCadena}
      required={obligatorio}
      disabled={deshabilitado}
      aria-invalid={Boolean(error)}
      aria-describedby={descritoPor}
      onBlur={onBlur}
      onChange={(evento) => onChange(evento.target.value)}
      className={unirClases(CLASE_CONTROL_BASE, clases?.control)}
    />
  )
}

function WidgetSeleccion({
  id,
  nombre,
  descripcion,
  obligatorio,
  deshabilitado,
  esquema,
  valor,
  error,
  onChange,
  onBlur,
  clases,
  textos,
}: PropsWidgetCampo) {
  const valorCadena = typeof valor === "string" ? valor : ""
  const descritoPor = idsDescripcionCampo(id, Boolean(descripcion), Boolean(error))
  const opciones = esquema.enum ?? []

  return (
    <select
      id={id}
      name={nombre}
      value={valorCadena}
      required={obligatorio}
      disabled={deshabilitado}
      aria-invalid={Boolean(error)}
      aria-describedby={descritoPor}
      onBlur={onBlur}
      onChange={(evento) => onChange(evento.target.value)}
      className={unirClases(CLASE_CONTROL_BASE, clases?.control)}
    >
      <option value="">{textos.seleccionarOpcion}</option>
      {opciones.map((opcion) => (
        <option key={opcion} value={opcion}>
          {opcion}
        </option>
      ))}
    </select>
  )
}

function WidgetBooleano({
  id,
  nombre,
  etiqueta,
  descripcion,
  obligatorio,
  deshabilitado,
  valor,
  error,
  onChange,
  onBlur,
  clases,
}: PropsWidgetCampo) {
  const marcado = Boolean(valor)
  const descritoPor = idsDescripcionCampo(id, Boolean(descripcion), Boolean(error))

  return (
    <label
      htmlFor={id}
      className={unirClases(
        "flex cursor-pointer items-center gap-2 text-sm font-medium text-texto",
        clases?.etiqueta,
      )}
    >
      <input
        id={id}
        name={nombre}
        type="checkbox"
        checked={marcado}
        required={obligatorio}
        disabled={deshabilitado}
        aria-invalid={Boolean(error)}
        aria-describedby={descritoPor}
        onBlur={onBlur}
        onChange={(evento) => onChange(evento.target.checked)}
        className="h-4 w-4 rounded-formularios border border-borde accent-primario focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primario disabled:cursor-not-allowed disabled:opacity-60"
      />
      <span>
        {etiqueta}
        {obligatorio ? (
          <span aria-hidden="true" className="ml-1 text-error">
            *
          </span>
        ) : null}
      </span>
    </label>
  )
}

const WIDGETS_BASICOS: RegistroWidgets = {
  texto: WidgetTexto,
  area_texto: WidgetTexto,
  textarea: WidgetTexto,
  numero: WidgetNumero,
  escala: WidgetNumero,
  fecha: WidgetFecha,
  seleccion: WidgetSeleccion,
  radio: WidgetSeleccion,
  booleano: WidgetBooleano,
  casilla: WidgetBooleano,
  interruptor: WidgetBooleano,
}

export interface PropsVistaRenderizador {
  formulario?: FormularioContrato
  version: VersionFormularioContrato
  secciones: SeccionResuelta[]
  control?: Control<Record<string, unknown>>
  valoresEstaticos?: Record<string, unknown>
  errores?: FieldErrors<Record<string, unknown>>
  guardandoBorrador?: boolean
  borradorGuardado?: RespuestaContrato
  enviando?: boolean
  errorEnvio?: string
  erroresGenerales?: string[]
  respuestaEnviada?: RespuestaContrato
  manejarGuardarBorrador?: () => void
  manejarEnvio?: (evento: FormEvent<HTMLFormElement>) => void
  className?: string
  clases?: ClasesRenderizador
  widgets?: RegistroWidgets
  textos?: TextosRenderizador
}

/**
 * Vista presentacional pura del renderizador de formularios (sin `fetch` ni estado global).
 * Exportada para facilitar pruebas deterministas de renderizado y personalización visual.
 */
export function VistaRenderizadorFormulario({
  formulario,
  version,
  secciones,
  control,
  valoresEstaticos,
  errores,
  guardandoBorrador = false,
  borradorGuardado,
  enviando = false,
  errorEnvio,
  erroresGenerales = [],
  respuestaEnviada,
  manejarGuardarBorrador,
  manejarEnvio,
  className,
  clases,
  widgets,
  textos: textosParciales,
}: PropsVistaRenderizador) {
  const prefijoId = useId()
  const textos: Required<TextosRenderizador> = { ...TEXTOS_DEFECTO, ...textosParciales }
  const registroWidgets: RegistroWidgets = { ...WIDGETS_BASICOS, ...widgets }
  const esquema = leerEsquemaJson(version.esquema)

  const tituloFormulario = formulario?.nombre ?? esquema.title ?? "Formulario"
  const descripcionFormulario = formulario?.descripcion || esquema.description
  const yaEnviada = respuestaEnviada?.estado === "enviada"
  const bloqueado = yaEnviada || enviando || guardandoBorrador

  const renderizarCampo = (campo: CampoResuelto) => {
    const idCampo = `${prefijoId}-${campo.nombre}`
    const Widget =
      registroWidgets[campo.widget] ??
      registroWidgets[campo.tipo] ??
      WIDGETS_BASICOS.texto
    const mensajeError = errores?.[campo.nombre]?.message
    const textoError = typeof mensajeError === "string" ? mensajeError : undefined
    const esBooleano = campo.tipo === "booleano" && !widgets?.[campo.widget]

    const renderizarControl = (
      valor: unknown,
      onChange: (nuevoValor: unknown) => void,
      onBlur: () => void,
    ) => (
      <div
        key={campo.nombre}
        className={unirClases("flex flex-col gap-1.5", clases?.campo)}
      >
        {!esBooleano ? (
          <label
            htmlFor={idCampo}
            className={unirClases("text-sm font-medium text-texto", clases?.etiqueta)}
          >
            {campo.etiqueta}
            {campo.obligatorio ? (
              <span aria-hidden="true" className="ml-1 text-error">
                *
              </span>
            ) : null}
          </label>
        ) : null}

        <Widget
          id={idCampo}
          nombre={campo.nombre}
          etiqueta={campo.etiqueta}
          descripcion={campo.descripcion}
          placeholder={campo.placeholder}
          obligatorio={campo.obligatorio}
          deshabilitado={yaEnviada}
          esquema={campo.esquema}
          widget={campo.widget}
          valor={valor}
          error={textoError}
          onChange={onChange}
          onBlur={onBlur}
          clases={clases}
          textos={textos}
        />

        {campo.descripcion ? (
          <p
            id={`${idCampo}-ayuda`}
            className={unirClases("text-xs text-texto-suave", clases?.ayuda)}
          >
            {campo.descripcion}
          </p>
        ) : null}

        {textoError ? (
          <p
            id={`${idCampo}-error`}
            role="alert"
            className={unirClases("text-xs font-medium text-error", clases?.error)}
          >
            {textoError}
          </p>
        ) : null}
      </div>
    )

    if (!control) {
      return renderizarControl(
        valoresEstaticos?.[campo.nombre] ?? (campo.tipo === "booleano" ? false : ""),
        () => {},
        () => {},
      )
    }

    return (
      <Controller
        key={campo.nombre}
        control={control}
        name={campo.nombre}
        rules={{
          required: campo.obligatorio ? textos.campoObligatorio : false,
        }}
        render={({ field }) =>
          renderizarControl(field.value, field.onChange, field.onBlur)
        }
      />
    )
  }

  return (
    <section
      className={unirClases(
        "rounded-formularios border border-borde bg-fondo p-6 font-formularios text-texto shadow-xs",
        className,
        clases?.contenedor,
      )}
    >
      <header
        className={unirClases("mb-6 border-b border-borde pb-4", clases?.encabezado)}
      >
        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <h2 className="text-xl font-semibold text-texto">{tituloFormulario}</h2>
          <span className="rounded-formularios bg-superficie px-2.5 py-0.5 text-xs font-medium text-texto-suave">
            {textos.versionEtiqueta} {version.numero}
          </span>
        </div>
        {descripcionFormulario ? (
          <p className="mt-1 text-sm text-texto-suave">{descripcionFormulario}</p>
        ) : null}
      </header>

      <form onSubmit={manejarEnvio} className="flex flex-col gap-6" noValidate>
        {secciones.map((seccion, indice) => (
          <fieldset
            key={seccion.titulo ?? `seccion-${indice}`}
            className={unirClases(
              "flex flex-col gap-4 rounded-formularios border border-borde bg-superficie p-4",
              clases?.seccion,
            )}
          >
            {seccion.titulo ? (
              <legend className="px-1 text-sm font-semibold text-texto">
                {seccion.titulo}
              </legend>
            ) : null}
            {seccion.descripcion ? (
              <p className="text-xs text-texto-suave">{seccion.descripcion}</p>
            ) : null}
            {seccion.campos.map(renderizarCampo)}
          </fieldset>
        ))}

        {errorEnvio || erroresGenerales.length > 0 ? (
          <div
            role="alert"
            className={unirClases(
              "flex flex-col gap-1 rounded-formularios border border-error bg-superficie px-3 py-2 text-sm text-error",
              clases?.error,
            )}
          >
            {errorEnvio ? <p>{errorEnvio}</p> : null}
            {erroresGenerales.length > 0 ? (
              <ul className="list-disc pl-5 text-xs">
                {erroresGenerales.map((detalle) => (
                  <li key={detalle}>{detalle}</li>
                ))}
              </ul>
            ) : null}
          </div>
        ) : null}

        {borradorGuardado && !yaEnviada ? (
          <p
            role="status"
            className={unirClases(
              "rounded-formularios border border-borde bg-superficie px-3 py-2 text-sm text-texto",
              clases?.estado,
            )}
          >
            {textos.borradorGuardado} (ID: {borradorGuardado.id})
          </p>
        ) : null}

        {respuestaEnviada ? (
          <p
            role="status"
            className={unirClases(
              "rounded-formularios border border-exito bg-superficie px-3 py-2 text-sm text-exito",
              clases?.estado,
            )}
          >
            {textos.envioExitoso} (ID: {respuestaEnviada.id})
          </p>
        ) : null}

        <div className="flex flex-wrap justify-end gap-3">
          {manejarGuardarBorrador ? (
            <button
              type="button"
              onClick={manejarGuardarBorrador}
              disabled={bloqueado}
              className={unirClases(
                "cursor-pointer rounded-formularios border border-borde bg-superficie px-4 py-2 text-sm font-medium text-texto transition-opacity hover:opacity-90 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primario disabled:cursor-not-allowed disabled:opacity-60",
                clases?.botonSecundario,
              )}
            >
              {guardandoBorrador ? textos.guardandoBorrador : textos.guardarBorrador}
            </button>
          ) : null}

          <button
            type="submit"
            disabled={bloqueado}
            className={unirClases(
              "cursor-pointer rounded-formularios bg-primario px-4 py-2 text-sm font-medium text-primario-contraste transition-opacity hover:opacity-90 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primario disabled:cursor-not-allowed disabled:opacity-60",
              clases?.boton,
            )}
          >
            {enviando ? textos.enviando : textos.enviar}
          </button>
        </div>
      </form>
    </section>
  )
}

function RenderizadorFormularioInterno({
  urlBase,
  formularioId,
  versionId,
  respuestaId,
  sujetoTipo,
  sujetoId,
  className,
  clases,
  widgets,
  textos: textosParciales,
  alGuardarBorrador,
  alEnviar,
  alErrorValidacion,
}: PropsRenderizadorFormulario) {
  const textos: Required<TextosRenderizador> = { ...TEXTOS_DEFECTO, ...textosParciales }
  const estado = useRenderizadorFormulario({
    urlBase,
    formularioId,
    versionId,
    respuestaId,
    sujetoTipo,
    sujetoId,
    alGuardarBorrador,
    alEnviar,
    alErrorValidacion,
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
        <p>{estado.errorCarga ?? textos.errorCarga}</p>
        <div>
          <button
            type="button"
            onClick={estado.reintentar}
            className={unirClases(
              "cursor-pointer rounded-formularios bg-primario px-3 py-1.5 text-xs font-medium text-primario-contraste",
              clases?.boton,
            )}
          >
            {textos.reintentar}
          </button>
        </div>
      </div>
    )
  }

  return (
    <VistaRenderizadorFormulario
      formulario={estado.formulario}
      version={estado.version}
      secciones={estado.secciones}
      control={estado.control}
      errores={estado.errores}
      guardandoBorrador={estado.guardandoBorrador}
      borradorGuardado={estado.borradorGuardado}
      enviando={estado.enviando}
      errorEnvio={estado.errorEnvio}
      erroresGenerales={estado.erroresGenerales}
      respuestaEnviada={estado.respuestaEnviada}
      manejarGuardarBorrador={estado.manejarGuardarBorrador}
      manejarEnvio={estado.manejarEnvio}
      className={className}
      clases={clases}
      widgets={widgets}
      textos={textos}
    />
  )
}

export interface PropsVistaPreviaFormulario {
  formulario?: FormularioContrato
  version: VersionFormularioContrato
  className?: string
  clases?: ClasesRenderizador
  widgets?: RegistroWidgets
  textos?: TextosRenderizador
}

/**
 * Vista previa interactiva sin llamadas HTTP para componer desde un host junto con
 * `EditorVersion` (vía prop `renderizarVistaPrevia`) sin acoplar microcomponentes.
 */
export function VistaPreviaFormulario({
  formulario,
  version,
  className,
  clases,
  widgets,
  textos: textosParciales,
}: PropsVistaPreviaFormulario) {
  const textos: Required<TextosRenderizador> = {
    ...TEXTOS_DEFECTO,
    enviar: "Vista previa (sin envío)",
    ...textosParciales,
  }
  const esquema = useMemo(() => leerEsquemaJson(version.esquema), [version.esquema])
  const secciones = useMemo(() => resolverSecciones(version), [version])
  const valoresIniciales = useMemo(() => construirValoresIniciales(esquema), [esquema])
  const { control, formState } = useForm<Record<string, unknown>>({
    values: valoresIniciales,
  })

  return (
    <VistaRenderizadorFormulario
      formulario={formulario}
      version={version}
      secciones={secciones}
      control={control}
      errores={formState.errors}
      enviando={false}
      manejarEnvio={(evento) => {
        evento.preventDefault()
      }}
      className={className}
      clases={clases}
      widgets={widgets}
      textos={textos}
    />
  )
}

/**
 * Microcomponente autocontenido de renderizado dinámico de formularios (DAS §3).
 * No depende de un layout, ruta ni estado global: provee su propio QueryClient interno
 * y recibe por props la URL base de la API, el identificador de formulario y la versión.
 */
export function RenderizadorFormulario(props: PropsRenderizadorFormulario) {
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
      <RenderizadorFormularioInterno {...props} />
    </QueryClientProvider>
  )
}
