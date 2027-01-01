import { useState, type SubmitEvent } from "react"
import { crearClienteAPI, parsearErrorAPI } from "@/api/cliente"

/** Creación mínima para iniciar el flujo de la demo en una base vacía. */
export function NuevoFormulario({ alCerrar }: { alCerrar: () => void }) {
  const [nombre, setNombre] = useState("")
  const [enCurso, setEnCurso] = useState(false)
  const [error, setError] = useState("")

  async function crear(evento: SubmitEvent<HTMLFormElement>) {
    evento.preventDefault()
    if (!nombre.trim() || enCurso) return
    setEnCurso(true)
    setError("")
    try {
      const resultado = await crearClienteAPI("").POST("/api/formularios", {
        body: { nombre: nombre.trim() },
        signal: AbortSignal.timeout(5000),
      })
      if (!resultado.data) {
        setError(
          parsearErrorAPI(
            resultado.response.status,
            resultado.error,
            "No se pudo crear el formulario.",
          ).message,
        )
        return
      }
      alCerrar()
    } catch {
      setError("No se pudo confirmar la creación. Revisa el listado antes de reintentar.")
    } finally {
      setEnCurso(false)
    }
  }

  return (
    <form
      onSubmit={crear}
      className="flex flex-col gap-4 rounded-formularios border border-borde bg-fondo p-6"
    >
      <h2 className="text-lg font-semibold">Nuevo formulario</h2>
      <label className="flex flex-col gap-1 text-sm">
        Nombre del formulario
        <input
          required
          maxLength={120}
          disabled={enCurso}
          value={nombre}
          onChange={(evento) => setNombre(evento.target.value)}
          className="rounded-formularios border border-borde px-3 py-2"
        />
      </label>
      {error && (
        <p role="alert" className="text-error">
          {error}
        </p>
      )}
      <div className="flex gap-2">
        <button
          type="submit"
          disabled={enCurso || !nombre.trim()}
          className="rounded-formularios bg-primario px-3 py-2 text-primario-contraste disabled:opacity-60"
        >
          {enCurso ? "Creando..." : "Crear formulario"}
        </button>
        <button
          type="button"
          disabled={enCurso}
          onClick={alCerrar}
          className="rounded-formularios border border-borde px-3 py-2"
        >
          Cancelar
        </button>
      </div>
    </form>
  )
}
