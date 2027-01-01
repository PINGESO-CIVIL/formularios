import { randomUUID } from "node:crypto"
import { expect, test, type Page } from "@playwright/test"
import { crearClienteUsuariosRoles } from "../src/api/externos/cliente-usuarios-roles"
import type { components } from "../src/api/externos/usuarios-roles"

function variable(nombre: string) {
  const valor = process.env[nombre]
  if (!valor) throw new Error(`Falta ${nombre}`)
  return valor
}

async function abrirListado(page: Page, estado: number) {
  const carga = page.waitForResponse(
    (r) => new URL(r.url()).pathname === "/api/formularios",
  )
  await page.goto("/")
  expect((await carga).status()).toBe(estado)
  await expect(page.getByText(/API real/)).toBeVisible()
}

async function crearFormulario(page: Page, nombre: string, estado: number) {
  await page.getByRole("button", { name: "Nuevo formulario" }).click()
  const campo = page.getByLabel("Nombre del formulario")
  await campo.fill(nombre)
  const respuesta = page.waitForResponse(
    (r) =>
      new URL(r.url()).pathname === "/api/formularios" && r.request().method() === "POST",
  )
  await page.getByRole("button", { name: "Crear formulario" }).click()
  expect((await respuesta).status()).toBe(estado)
}

test("sin sesión la web informa el rechazo de la API", async ({ page }) => {
  await abrirListado(page, 401)
  await expect(page.getByRole("alert")).toBeVisible()
})

test("la sesión de lectura de PT6 permite listar pero no crear formularios", async ({
  page,
}) => {
  const pt6 = variable("INTEGRACION_PT6_URL")
  const datos: components["schemas"]["SolicitudSesion"] = {
    correo: variable("INTEGRACION_CORREO"),
    contrasena: variable("INTEGRACION_CONTRASENA"),
  }
  const login = await page.request.post(new URL("/api/sesiones", pt6).href, {
    data: datos,
    timeout: 5000,
  })
  expect(login.ok(), "PT6 debe iniciar la sesión de lectura").toBeTruthy()
  const sesion = (await page.context().cookies()).find((c) => c.name === "sesion")
  expect(sesion?.httpOnly).toBe(true)
  expect(sesion?.secure).toBe(true)
  expect(sesion?.sameSite).toBe("Lax")
  await abrirListado(page, 200)
  await expect(page.getByRole("heading", { name: "Formularios", level: 2 })).toBeVisible()
  await crearFormulario(page, "Operación sin permiso", 403)
  await expect(page.getByRole("alert")).toBeVisible()
  await expect(page.getByLabel("Nombre del formulario")).toHaveValue(
    "Operación sin permiso",
  )
})

test("publica un borrador, responde y consulta el envío con JWT de desarrollo de PT6", async ({
  page,
  baseURL,
}) => {
  const pt6 = crearClienteUsuariosRoles(variable("INTEGRACION_PT6_URL"))
  const { data } = await pt6.POST("/api/dev/tokens", {
    body: { permisos_extra: ["formularios:administrar", "respuestas:operar"] },
    signal: AbortSignal.timeout(5000),
  })
  if (!data?.token || !baseURL) throw new Error("Se requiere PT6 en dev y una URL web")
  // Este token de desarrollo no establece una sesión de login. Solo vive en el contexto aislado de la prueba.
  await page.context().addCookies([
    {
      name: "sesion",
      value: data.token,
      url: baseURL,
      httpOnly: true,
      secure: true,
      sameSite: "Lax",
    },
  ])
  const nombre = `Encuesta web ${randomUUID()}`
  await abrirListado(page, 200)
  await crearFormulario(page, nombre, 201)
  await page.getByPlaceholder("Buscar por nombre...").fill(nombre)
  const fila = page.getByRole("row").filter({ hasText: nombre })
  await fila.getByRole("button", { name: "Nuevo borrador" }).click()
  const editor = page.getByLabel(/Esquema JSON/)
  const rechazo = page.waitForResponse((r) => r.request().method() === "PUT")
  await editor.fill('{"type":"array","properties":{}}')
  await page.getByRole("button", { name: "Guardar borrador" }).click()
  expect((await rechazo).status()).toBe(422)
  await expect(page.getByRole("alert")).toContainText("/esquema/type")
  await editor.fill(
    JSON.stringify({
      type: "object",
      properties: { comentario: { type: "string", title: "Comentario" } },
      required: ["comentario"],
    }),
  )
  await page.getByRole("button", { name: "Guardar borrador" }).click()
  await expect(page.getByText(/guardado correctamente/)).toBeVisible()
  await page.getByRole("button", { name: "Publicar versión" }).click()
  await expect(page.getByText(/publicada correctamente/)).toBeVisible()
  await expect(editor).toBeDisabled()
  await expect(page.getByRole("button", { name: "Guardar borrador" })).toBeDisabled()
  await page.getByRole("button", { name: "Renderizador" }).click()
  await expect(page.getByLabel(/Comentario/)).toBeVisible()
  await page.getByRole("button", { name: "Listado formularios" }).click()
  await page.getByPlaceholder("Buscar por nombre...").fill(nombre)
  await fila.getByRole("button", { name: "Responder" }).click()
  await page.getByLabel(/Comentario/).fill("Prueba de integración")
  const envio = page.waitForResponse((r) => r.url().endsWith("/enviar"))
  await page.getByRole("button", { name: "Enviar respuesta" }).click()
  const respuesta = await envio
  expect(respuesta.status()).toBe(200)
  const { id } = await respuesta.json()
  expect(id).toBeTruthy()
  await expect(page.getByText("Respuesta enviada correctamente.")).toBeVisible()
  await page.getByRole("button", { name: "Listado respuestas" }).click()
  await expect(page.getByRole("row").filter({ hasText: id })).toContainText("enviada")
})
