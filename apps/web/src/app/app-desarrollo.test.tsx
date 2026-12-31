import { renderToStaticMarkup } from "react-dom/server"
import { expect, test } from "vitest"
import * as ejemplos from "@/mocks/datos-formularios"
import { AppDesarrollo } from "./app-desarrollo"

test("la app de desarrollo muestra el título y los formularios genéricos de demostración", () => {
  const html = renderToStaticMarkup(<AppDesarrollo ejemplos={ejemplos} />)
  expect(html).toContain("Formularios")
  expect(html).toContain("Encuesta de satisfacción")
  expect(html).toContain("Checklist de inspección")
  expect(html).toContain("Consentimiento informado")
})

test("la API real permite indicar UUID sin ofrecer formularios simulados", () => {
  const html = renderToStaticMarkup(<AppDesarrollo />)
  expect(html).toContain("API real")
  expect(html).toContain("Formulario ID (UUID)")
  expect(html).toContain("Versión ID (UUID)")
  for (const { formulario } of ejemplos.LISTA_FORMULARIOS_DEMO) {
    expect(html).not.toContain(formulario.nombre)
  }
})
