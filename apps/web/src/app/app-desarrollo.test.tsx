import { renderToStaticMarkup } from "react-dom/server"
import { expect, test } from "vitest"
import { AppDesarrollo } from "./app-desarrollo"

test("la app de desarrollo muestra el título y los formularios genéricos de demostración", () => {
  const html = renderToStaticMarkup(<AppDesarrollo />)
  expect(html).toContain("Formularios")
  expect(html).toContain("Encuesta de satisfacción")
  expect(html).toContain("Checklist de inspección")
  expect(html).toContain("Consentimiento informado")
})
