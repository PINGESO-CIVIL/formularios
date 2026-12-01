import { useState, type CSSProperties } from "react"
import { RenderizadorFormulario } from "@/componentes/renderizador-formulario/renderizador-formulario"
import {
  FORMULARIO_ENCUESTA_ID,
  LISTA_FORMULARIOS_DEMO,
  VERSION_ENCUESTA_ID,
} from "@/mocks/datos-formularios"

type NombreTemaDemo = "base" | "alterno"

const FORMULARIO_SEED_ID = "d3400000-0000-4000-8000-000000000001"
const VERSION_SEED_ID = "d3400000-0000-4000-8000-000000000002"

const ESTILOS_TEMA_ALTERNO: CSSProperties = {
  "--formularios-primario": "oklch(0.48 0.14 165)",
  "--formularios-superficie": "oklch(0.96 0.015 165)",
  "--formularios-radio": "0.25rem",
} as CSSProperties

/**
 * App de desarrollo local para probar los microcomponentes con MSW o contra la API real
 * vía proxy `/api` (DAS §3). No se exporta ni se publica en `@pingeso-civil/formularios-ui`.
 */
export function AppDesarrollo() {
  const usaMocks = import.meta.env.VITE_MOCKS === "true"
  const [seleccion, setSeleccion] = useState(
    usaMocks
      ? { formularioId: FORMULARIO_ENCUESTA_ID, versionId: VERSION_ENCUESTA_ID }
      : { formularioId: FORMULARIO_SEED_ID, versionId: VERSION_SEED_ID },
  )
  const [tema, setTema] = useState<NombreTemaDemo>("base")

  return (
    <div
      style={tema === "alterno" ? ESTILOS_TEMA_ALTERNO : undefined}
      className="min-h-screen bg-superficie px-4 py-8 font-formularios text-texto"
    >
      <div className="mx-auto flex max-w-2xl flex-col gap-6">
        <header className="flex flex-col gap-2">
          <h1 className="text-2xl font-bold text-texto">Formularios</h1>
          <p className="text-sm text-texto-suave">
            App de desarrollo local ({usaMocks ? "MSW" : "API real"}). Permite probar el
            microcomponente renderizador, guardado de borrador, envío con errores 422 por
            campo y personalización por variables CSS.
          </p>
        </header>

        <section
          aria-label="Controles de demostración"
          className="flex flex-col gap-4 rounded-formularios border border-borde bg-fondo p-4"
        >
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div className="flex flex-wrap items-center gap-2">
              {LISTA_FORMULARIOS_DEMO.map(({ formulario, version }) => {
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

          {!usaMocks ? (
            <div className="grid gap-3 border-t border-borde pt-3 sm:grid-cols-2">
              <label className="flex flex-col gap-1 text-xs text-texto-suave">
                <span>Formulario ID (UUID)</span>
                <input
                  type="text"
                  value={seleccion.formularioId}
                  onChange={(evento) =>
                    setSeleccion((prev) => ({
                      ...prev,
                      formularioId: evento.target.value.trim(),
                    }))
                  }
                  className="rounded-formularios border border-borde bg-fondo px-2 py-1 text-xs text-texto"
                />
              </label>
              <label className="flex flex-col gap-1 text-xs text-texto-suave">
                <span>Versión ID (UUID)</span>
                <input
                  type="text"
                  value={seleccion.versionId}
                  onChange={(evento) =>
                    setSeleccion((prev) => ({
                      ...prev,
                      versionId: evento.target.value.trim(),
                    }))
                  }
                  className="rounded-formularios border border-borde bg-fondo px-2 py-1 text-xs text-texto"
                />
              </label>
            </div>
          ) : null}
        </section>

        <RenderizadorFormulario
          urlBase=""
          formularioId={seleccion.formularioId}
          versionId={seleccion.versionId}
        />
      </div>
    </div>
  )
}
