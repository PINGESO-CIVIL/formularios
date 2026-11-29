import { renderToStaticMarkup } from "react-dom/server"
import { describe, expect, test } from "vitest"
import {
  VistaRenderizadorFormulario,
  type PropsWidgetCampo,
} from "./renderizador-formulario"
import {
  construirValoresIniciales,
  normalizarDatosEnvio,
  resolverSecciones,
  resolverTipoCampo,
} from "./use-renderizador-formulario"
import {
  LISTA_VERSIONES_DEMO,
  VERSION_ENCUESTA_ID,
  VERSIONES_SIMULADAS,
} from "@/mocks/datos-formularios"

describe("renderizador-formulario (Hito 1)", () => {
  test("resuelve correctamente los cinco tipos básicos desde JSON Schema", () => {
    expect(resolverTipoCampo({ type: "string" })).toBe("texto")
    expect(resolverTipoCampo({ type: "integer" })).toBe("numero")
    expect(resolverTipoCampo({ type: "number" })).toBe("numero")
    expect(resolverTipoCampo({ type: "string", format: "date" })).toBe("fecha")
    expect(resolverTipoCampo({ type: "string", enum: ["a", "b"] })).toBe("seleccion")
    expect(resolverTipoCampo({ type: "boolean" })).toBe("booleano")
  })

  test("renderiza los cinco campos básicos con etiquetas, secciones y accesibilidad", () => {
    const encuesta = VERSIONES_SIMULADAS[VERSION_ENCUESTA_ID]
    const secciones = resolverSecciones(encuesta)
    const valores = construirValoresIniciales(encuesta.esquema)

    const html = renderToStaticMarkup(
      <VistaRenderizadorFormulario
        version={encuesta}
        secciones={secciones}
        valoresEstaticos={valores}
        errores={{
          calificacion: { type: "required", message: "Este campo es obligatorio." },
        }}
      />,
    )

    expect(html).toContain("Encuesta de satisfacción")
    expect(html).toContain("<fieldset")
    expect(html).toContain("<legend")
    expect(html).toContain('type="number"')
    expect(html).toContain("<select")
    expect(html).toContain('type="date"')
    expect(html).toContain('type="checkbox"')
    expect(html).toContain("<textarea")
    expect(html).toContain('aria-invalid="true"')
    expect(html).toContain('role="alert"')
    expect(html).toContain("Este campo es obligatorio.")
  })

  test("permite inyectar widgets, clases y textos personalizados sin modificar el paquete", () => {
    const encuesta = VERSIONES_SIMULADAS[VERSION_ENCUESTA_ID]
    const secciones = resolverSecciones(encuesta)

    function WidgetTextoPersonalizado({ id, nombre }: PropsWidgetCampo) {
      return <input id={id} name={nombre} data-widget="personalizado" />
    }

    const html = renderToStaticMarkup(
      <VistaRenderizadorFormulario
        version={encuesta}
        secciones={secciones}
        className="contenedor-producto"
        clases={{ boton: "boton-producto" }}
        widgets={{ texto: WidgetTextoPersonalizado }}
        textos={{ enviar: "Confirmar encuesta" }}
      />,
    )

    expect(html).toContain("contenedor-producto")
    expect(html).toContain("boton-producto")
    expect(html).toContain('data-widget="personalizado"')
    expect(html).toContain("Confirmar encuesta")
  })

  test("normaliza números y omite campos opcionales vacíos antes del envío", () => {
    const encuesta = VERSIONES_SIMULADAS[VERSION_ENCUESTA_ID]
    const normalizados = normalizarDatosEnvio(
      {
        calificacion: "4",
        canal_atencion: "presencial",
        fecha_atencion: "2026-11-28",
        recomendaria: true,
        comentario: "",
      },
      encuesta.esquema,
    )

    expect(normalizados).toEqual({
      calificacion: 4,
      canal_atencion: "presencial",
      fecha_atencion: "2026-11-28",
      recomendaria: true,
    })
  })

  test("los datos simulados de demostración son genéricos y no contienen productos reales", () => {
    const serializado = JSON.stringify(LISTA_VERSIONES_DEMO).toLowerCase()
    for (const prohibido of ["inverfit", "mad360", "gatica", "skinlaser", "to usach"]) {
      expect(serializado).not.toContain(prohibido)
    }
  })
})
