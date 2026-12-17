import { setupServer } from "msw/node"
import { afterAll, afterEach, beforeAll, expect, test } from "vitest"
import { crearClienteAPI } from "@/api/cliente"
import {
  FORMULARIO_CHECKLIST_ID,
  FORMULARIO_CONSENTIMIENTO_ID,
  FORMULARIO_ENCUESTA_ID,
  FORMULARIOS_SIMULADOS,
  VERSION_BORRADOR_ENCUESTA_ID,
  VERSION_CONSENTIMIENTO_ID,
  VERSION_ENCUESTA_ID,
  VERSIONES_SIMULADAS,
} from "./datos-formularios"
import { handlers, reiniciarRespuestasSimuladas } from "./handlers"

const servidor = setupServer(...handlers)
const urlBase = "http://formularios.test"
const formulario = { params: { path: { id: FORMULARIO_ENCUESTA_ID } } }
const version = {
  params: {
    path: { id: FORMULARIO_ENCUESTA_ID, version_id: VERSION_BORRADOR_ENCUESTA_ID },
  },
}
const formularioInicial = FORMULARIOS_SIMULADOS[FORMULARIO_ENCUESTA_ID]
const versionInicial = VERSIONES_SIMULADAS[VERSION_BORRADOR_ENCUESTA_ID]

beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }))
afterAll(() => servidor.close())
afterEach(() => {
  reiniciarRespuestasSimuladas()
  FORMULARIOS_SIMULADOS[FORMULARIO_ENCUESTA_ID] = formularioInicial
  VERSIONES_SIMULADAS[VERSION_BORRADOR_ENCUESTA_ID] = versionInicial
})

function esperarProblema(
  { response, error }: { response: Response; error?: unknown },
  estado: number,
  ubicacion?: string,
) {
  expect(response.status).toBe(estado)
  expect(response.headers.get("Content-Type")).toContain("application/problem+json")
  expect(error).toMatchObject({ status: estado, detail: expect.any(String) })
  if (ubicacion) {
    expect(error).toMatchObject({
      errors: expect.arrayContaining([expect.objectContaining({ location: ubicacion })]),
    })
  }
}

test("MSW lista versiones y conserva el formulario archivado en el filtro correspondiente", async () => {
  const cliente = crearClienteAPI(urlBase)
  const lista = await cliente.GET("/api/formularios", {
    params: { query: { estado: "activo", busqueda: "ENCUESTA", limite: 1 } },
  })
  expect(lista.data).toMatchObject({
    total: 1,
    limite: 1,
    elementos: [{ id: FORMULARIO_ENCUESTA_ID }],
  })
  const versiones = await cliente.GET("/api/formularios/{id}/versiones", formulario)
  expect(versiones.data).toMatchObject({
    total: 2,
    elementos: expect.arrayContaining([
      expect.objectContaining({ id: VERSION_ENCUESTA_ID, estado: "publicada" }),
      expect.objectContaining({ id: VERSION_BORRADOR_ENCUESTA_ID, estado: "borrador" }),
    ]),
  })
  const archivo = await cliente.POST("/api/formularios/{id}/archivar", formulario)
  expect(archivo.data).toMatchObject({ id: FORMULARIO_ENCUESTA_ID, estado: "archivado" })
  const archivados = await cliente.GET("/api/formularios", {
    params: { query: { estado: "archivado", desplazamiento: 1 } },
  })
  expect(archivados.data).toMatchObject({ total: 1, elementos: [] })
  const ausente = { params: { path: { id: "inexistente" } } }
  esperarProblema(await cliente.GET("/api/formularios/{id}", ausente), 404)
  esperarProblema(await cliente.GET("/api/formularios/{id}/versiones", ausente), 404)
  esperarProblema(await cliente.POST("/api/formularios/{id}/archivar", ausente), 404)
})

test("MSW valida el esquema, guarda el borrador y preserva la versión publicada", async () => {
  const cliente = crearClienteAPI(urlBase)
  esperarProblema(
    await cliente.PUT("/api/formularios/{id}/versiones/{version_id}", {
      ...version,
      body: { esquema: { type: "array" } },
    }),
    422,
    "/esquema/type",
  )
  const esquema = { type: "object", properties: { nombre: { type: "string" } } }
  const edicion = { ...version, body: { esquema } }
  const guardada = await cliente.PUT(
    "/api/formularios/{id}/versiones/{version_id}",
    edicion,
  )
  expect(guardada.data).toMatchObject({ esquema, esquema_ui: {}, notas: "" })
  const publicada = await cliente.POST(
    "/api/formularios/{id}/versiones/{version_id}/publicar",
    version,
  )
  expect(publicada.data).toMatchObject({ estado: "publicada", esquema })
  esperarProblema(
    await cliente.PUT("/api/formularios/{id}/versiones/{version_id}", edicion),
    409,
  )
  esperarProblema(
    await cliente.POST("/api/formularios/{id}/versiones/{version_id}/publicar", version),
    409,
  )

  const versionAjena = {
    params: {
      path: { id: FORMULARIO_CHECKLIST_ID, version_id: VERSION_BORRADOR_ENCUESTA_ID },
    },
  }
  esperarProblema(
    await cliente.GET("/api/formularios/{id}/versiones/{version_id}", versionAjena),
    404,
  )
  esperarProblema(
    await cliente.PUT("/api/formularios/{id}/versiones/{version_id}", {
      ...versionAjena,
      body: { esquema },
    }),
    404,
  )
  esperarProblema(
    await cliente.POST(
      "/api/formularios/{id}/versiones/{version_id}/publicar",
      versionAjena,
    ),
    404,
  )
})

test("MSW devuelve errores de validación por campo y mantiene la respuesta enviada", async () => {
  const cliente = crearClienteAPI(urlBase)
  const creada = await cliente.POST("/api/respuestas", {
    body: {
      formulario_id: FORMULARIO_CONSENTIMIENTO_ID,
      version_id: VERSION_CONSENTIMIENTO_ID,
    },
  })
  expect(creada.response.status).toBe(201)
  if (!creada.data) throw new Error("MSW no devolvió el borrador")
  const { id } = creada.data
  const respuesta = { params: { path: { id } } }
  const datos = {
    nombre_completo: "Ana Pérez",
    fecha_aceptacion: "2026-12-01",
    modalidad: "presencial",
    acepta_terminos: true,
  }
  const enviar = (datosFinales?: Record<string, unknown>) =>
    cliente.POST("/api/respuestas/{id}/enviar", {
      ...respuesta,
      body: { datos: datosFinales },
    })

  esperarProblema(await enviar(), 422, "/datos/nombre_completo")
  esperarProblema(await enviar({ ...datos, modalidad: "otra" }), 422, "/datos/modalidad")
  esperarProblema(
    await enviar({ ...datos, acepta_terminos: false }),
    422,
    "/datos/acepta_terminos",
  )
  for (const edad of [17, 121, 18.5, "18"]) {
    esperarProblema(await enviar({ ...datos, edad }), 422, "/datos/edad")
  }
  const guardada = await cliente.PUT("/api/respuestas/{id}", {
    ...respuesta,
    body: { datos },
  })
  expect(guardada.data).toMatchObject({ estado: "borrador", datos })
  const enviada = await enviar()
  expect(enviada.data).toMatchObject({ estado: "enviada", datos })
  esperarProblema(
    await cliente.PUT("/api/respuestas/{id}", { ...respuesta, body: { datos: {} } }),
    409,
  )
  esperarProblema(await enviar(), 409)

  const lista = await cliente.GET("/api/respuestas", {
    params: {
      query: {
        estado: "enviada",
        formulario_id: FORMULARIO_CONSENTIMIENTO_ID,
        version_id: VERSION_CONSENTIMIENTO_ID,
      },
    },
  })
  expect(lista.data).toMatchObject({ total: 1, elementos: [{ id, datos }] })
  for (const query of [
    { estado: "borrador" as const },
    { formulario_id: FORMULARIO_ENCUESTA_ID },
    { version_id: VERSION_ENCUESTA_ID },
  ]) {
    const filtrada = await cliente.GET("/api/respuestas", { params: { query } })
    expect(filtrada.data).toMatchObject({ total: 0, elementos: [] })
  }
  const ausente = { params: { path: { id: "inexistente" } } }
  esperarProblema(await cliente.GET("/api/respuestas/{id}", ausente), 404)
  esperarProblema(
    await cliente.PUT("/api/respuestas/{id}", { ...ausente, body: { datos: {} } }),
    404,
  )
  esperarProblema(
    await cliente.POST("/api/respuestas/{id}/enviar", { ...ausente, body: {} }),
    404,
  )
})
