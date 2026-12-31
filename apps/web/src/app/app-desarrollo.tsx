import { useState, type CSSProperties } from "react"
import {
  PERMISO_FORMULARIOS_ADMINISTRAR,
  PERMISO_RESPUESTAS_ADMINISTRAR,
  PERMISO_RESPUESTAS_OPERAR,
} from "@/api/cliente"
import { EditorVersion } from "@/componentes/editor-version/editor-version"
import { ListadoFormularios } from "@/componentes/listado-formularios/listado-formularios"
import { ListadoRespuestas } from "@/componentes/listado-respuestas/listado-respuestas"
import {
  RenderizadorFormulario,
  VistaPreviaFormulario,
} from "@/componentes/renderizador-formulario/renderizador-formulario"
type NombreTemaDemo = "base" | "alterno"
type VistaDemo = "renderizador" | "formularios" | "editor" | "respuestas"
type PerfilPermisosDemo = "admin_completo" | "operador" | "solo_lectura"

const FORMULARIO_SEED_ID = "d3400000-0000-4000-8000-000000000001"
const VERSION_SEED_ID = "d3400000-0000-4000-8000-000000000002"

const PERMISOS_POR_PERFIL: Record<PerfilPermisosDemo, string[]> = {
  admin_completo: [
    PERMISO_FORMULARIOS_ADMINISTRAR,
    PERMISO_RESPUESTAS_OPERAR,
    PERMISO_RESPUESTAS_ADMINISTRAR,
  ],
  operador: [PERMISO_RESPUESTAS_OPERAR],
  solo_lectura: [],
}

const ESTILOS_TEMA_ALTERNO: CSSProperties = {
  "--formularios-primario": "oklch(0.48 0.14 165)",
  "--formularios-superficie": "oklch(0.96 0.015 165)",
  "--formularios-radio": "0.25rem",
} as CSSProperties

/**
 * App de desarrollo local para probar los cuatro microcomponentes con MSW o contra la API real
 * vía proxy `/api` (DAS §3). Compone `EditorVersion` con `VistaPreviaFormulario` por props
 * sin acoplar los microcomponentes entre sí. No se publica en `@pingeso-civil/formularios-ui`.
 */
export function AppDesarrollo({
  ejemplos,
}: {
  ejemplos?: typeof import("@/mocks/datos-formularios")
}) {
  const usaMocks = ejemplos !== undefined
  const [vista, setVista] = useState<VistaDemo>("renderizador")
  const [perfil, setPerfil] = useState<PerfilPermisosDemo>("admin_completo")
  const [seleccion, setSeleccion] = useState(
    usaMocks
      ? {
          formularioId: ejemplos.FORMULARIO_ENCUESTA_ID,
          versionId: ejemplos.VERSION_ENCUESTA_ID,
        }
      : { formularioId: FORMULARIO_SEED_ID, versionId: VERSION_SEED_ID },
  )
  const [editorDestino, setEditorDestino] = useState(
    usaMocks
      ? {
          formularioId: ejemplos.FORMULARIO_ENCUESTA_ID,
          versionId: ejemplos.VERSION_BORRADOR_ENCUESTA_ID,
        }
      : { formularioId: FORMULARIO_SEED_ID, versionId: VERSION_SEED_ID },
  )
  const [tema, setTema] = useState<NombreTemaDemo>("base")

  const permisos = PERMISOS_POR_PERFIL[perfil]

  return (
    <div
      style={tema === "alterno" ? ESTILOS_TEMA_ALTERNO : undefined}
      className="min-h-screen bg-superficie px-4 py-8 font-formularios text-texto"
    >
      <div className="mx-auto flex max-w-4xl flex-col gap-6">
        <header className="flex flex-col gap-2">
          <h1 className="text-2xl font-bold text-texto">Formularios</h1>
          <p className="text-sm text-texto-suave">
            App de desarrollo local ({usaMocks ? "MSW" : "API real"}). Permite probar los
            microcomponentes independientes: renderizador, listado de formularios, editor
            de versión y listado de respuestas.
          </p>
        </header>

        <section
          aria-label="Controles de demostración"
          className="flex flex-col gap-4 rounded-formularios border border-borde bg-fondo p-4"
        >
          <div className="flex flex-wrap items-center justify-between gap-3">
            <nav aria-label="Microcomponentes" className="flex flex-wrap gap-2">
              {(
                [
                  ["renderizador", "Renderizador"],
                  ["formularios", "Listado formularios"],
                  ["editor", "Editor versión"],
                  ["respuestas", "Listado respuestas"],
                ] as const
              ).map(([clave, etiqueta]) => {
                const activa = vista === clave
                return (
                  <button
                    key={clave}
                    type="button"
                    aria-pressed={activa}
                    onClick={() => setVista(clave)}
                    className={
                      activa
                        ? "cursor-pointer rounded-formularios bg-primario px-3 py-1.5 text-sm font-medium text-primario-contraste"
                        : "cursor-pointer rounded-formularios border border-borde bg-superficie px-3 py-1.5 text-sm font-medium text-texto"
                    }
                  >
                    {etiqueta}
                  </button>
                )
              })}
            </nav>

            <div className="flex flex-wrap items-center gap-3">
              <label className="flex items-center gap-2 text-xs text-texto-suave">
                <span>Permisos demo:</span>
                <select
                  value={perfil}
                  onChange={(evento) =>
                    setPerfil(evento.target.value as PerfilPermisosDemo)
                  }
                  className="rounded-formularios border border-borde bg-fondo px-2 py-1 text-xs text-texto"
                >
                  <option value="admin_completo">Administrador completo</option>
                  <option value="operador">Operador (respuestas:operar)</option>
                  <option value="solo_lectura">Solo lectura</option>
                </select>
              </label>

              <label className="flex items-center gap-2 text-xs text-texto-suave">
                <span>Tema visual:</span>
                <select
                  value={tema}
                  onChange={(evento) => setTema(evento.target.value as NombreTemaDemo)}
                  className="rounded-formularios border border-borde bg-fondo px-2 py-1 text-xs text-texto"
                >
                  <option value="base">Base (por defecto)</option>
                  <option value="alterno">Alterno (variables CSS)</option>
                </select>
              </label>
            </div>
          </div>

          {usaMocks && vista === "renderizador" ? (
            <div className="flex flex-wrap items-center gap-2 border-t border-borde pt-3">
              {ejemplos.LISTA_FORMULARIOS_DEMO.map(({ formulario, version }) => {
                const activa =
                  formulario.id === seleccion.formularioId &&
                  version.id === seleccion.versionId
                return (
                  <button
                    key={version.id}
                    type="button"
                    onClick={() =>
                      setSeleccion({
                        formularioId: formulario.id,
                        versionId: version.id,
                      })
                    }
                    aria-pressed={activa}
                    className={
                      activa
                        ? "cursor-pointer rounded-formularios bg-primario px-3 py-1.5 text-sm font-medium text-primario-contraste"
                        : "cursor-pointer rounded-formularios border border-borde bg-superficie px-3 py-1.5 text-sm font-medium text-texto"
                    }
                  >
                    {formulario.nombre}
                  </button>
                )
              })}
            </div>
          ) : null}

          {!usaMocks && (vista === "renderizador" || vista === "editor") ? (
            <div className="grid gap-3 border-t border-borde pt-3 sm:grid-cols-2">
              <label className="flex flex-col gap-1 text-xs text-texto-suave">
                <span>Formulario ID (UUID)</span>
                <input
                  type="text"
                  value={
                    vista === "editor"
                      ? editorDestino.formularioId
                      : seleccion.formularioId
                  }
                  onChange={(evento) => {
                    const valor = evento.target.value.trim()
                    if (vista === "editor") {
                      setEditorDestino((prev) => ({ ...prev, formularioId: valor }))
                    } else {
                      setSeleccion((prev) => ({ ...prev, formularioId: valor }))
                    }
                  }}
                  className="rounded-formularios border border-borde bg-fondo px-2 py-1 text-xs text-texto"
                />
              </label>
              <label className="flex flex-col gap-1 text-xs text-texto-suave">
                <span>Versión ID (UUID)</span>
                <input
                  type="text"
                  value={
                    vista === "editor" ? editorDestino.versionId : seleccion.versionId
                  }
                  onChange={(evento) => {
                    const valor = evento.target.value.trim()
                    if (vista === "editor") {
                      setEditorDestino((prev) => ({ ...prev, versionId: valor }))
                    } else {
                      setSeleccion((prev) => ({ ...prev, versionId: valor }))
                    }
                  }}
                  className="rounded-formularios border border-borde bg-fondo px-2 py-1 text-xs text-texto"
                />
              </label>
            </div>
          ) : null}
        </section>

        {vista === "renderizador" ? (
          <RenderizadorFormulario
            urlBase=""
            formularioId={seleccion.formularioId}
            versionId={seleccion.versionId}
            permisos={permisos}
          />
        ) : vista === "formularios" ? (
          <ListadoFormularios
            urlBase=""
            permisos={permisos}
            alResponder={(formulario, versionId) => {
              setSeleccion({ formularioId: formulario.id, versionId })
              setVista("renderizador")
            }}
            alEditarVersion={(formulario, versionId) => {
              setEditorDestino({ formularioId: formulario.id, versionId })
              setVista("editor")
            }}
          />
        ) : vista === "editor" ? (
          <EditorVersion
            urlBase=""
            formularioId={editorDestino.formularioId}
            versionId={editorDestino.versionId}
            permisos={permisos}
            renderizarVistaPrevia={({ formulario, version }) => (
              <VistaPreviaFormulario formulario={formulario} version={version} />
            )}
          />
        ) : (
          <ListadoRespuestas urlBase="" permisos={permisos} />
        )}
      </div>
    </div>
  )
}
