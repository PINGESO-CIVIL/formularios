import { renderToStaticMarkup } from "react-dom/server"
import { http, HttpResponse } from "msw"
import { setupServer } from "msw/node"
import { afterAll, afterEach, beforeAll, describe, expect, test } from "vitest"
import { ErrorRespuestaAPI, leerEsquemaJson, type RespuestaContrato } from "@/api/cliente"
import {
  FORMULARIO_CONSENTIMIENTO_ID,
  FORMULARIO_ENCUESTA_ID,
  FORMULARIOS_SIMULADOS,
  LISTA_FORMULARIOS_DEMO,
  VERSION_CONSENTIMIENTO_ID,
  VERSION_ENCUESTA_ID,
  VERSIONES_SIMULADAS,
} from "@/mocks/datos-formularios"
import { handlers, reiniciarRespuestasSimuladas } from "@/mocks/handlers"
import {
  RenderizadorFormulario,
  VistaPreviaFormulario,
  VistaRenderizadorFormulario,
  type PropsWidgetCampo,
} from "./renderizador-formulario"
import {
  enviarRespuestaDefinitiva,
  guardarBorradorRespuesta,
  obtenerRespuesta,
  obtenerVersionFormulario,
} from "./renderizador-formulario.api"
import {
  aplicarErroresServidor,
  construirValoresIniciales,
  normalizarDatosEnvio,
  resolverSecciones,
  resolverTipoCampo,
} from "./use-renderizador-formulario"

const URL_BASE_PRUEBA = "http://localhost:5140"
const servidorMsw = setupServer(...handlers)

beforeAll(() => {
  servidorMsw.listen({ onUnhandledRequest: "error" })
})

afterEach(() => {
  servidorMsw.resetHandlers()
  reiniciarRespuestasSimuladas()
})

afterAll(() => {
  servidorMsw.close()
})

describe("renderizador-formulario (Hito 1 y Hito 2)", () => {
  test("resuelve correctamente los cinco tipos básicos y widgets de form-schema.md", () => {
    expect(resolverTipoCampo({ type: "string" })).toBe("texto")
    expect(resolverTipoCampo({ type: "string" }, "area_texto")).toBe("texto")
    expect(resolverTipoCampo({ type: "integer" })).toBe("numero")
    expect(resolverTipoCampo({ type: "integer" }, "escala")).toBe("numero")
    expect(resolverTipoCampo({ type: "number" })).toBe("numero")
    expect(resolverTipoCampo({ type: "string", format: "date" })).toBe("fecha")
    expect(resolverTipoCampo({ type: "string", enum: ["a", "b"] })).toBe("seleccion")
    expect(resolverTipoCampo({ type: "string", enum: ["a", "b"] }, "radio")).toBe(
      "seleccion",
    )
    expect(resolverTipoCampo({ type: "boolean" })).toBe("booleano")
    expect(resolverTipoCampo({ type: "boolean" }, "casilla")).toBe("booleano")
    expect(resolverTipoCampo({ type: "boolean" }, "interruptor")).toBe("booleano")
  })

  test("renderiza campos básicos, botón guardar borrador, estado borrador y errores 422 por campo", () => {
    const formulario = FORMULARIOS_SIMULADOS[FORMULARIO_ENCUESTA_ID]
    const encuesta = VERSIONES_SIMULADAS[VERSION_ENCUESTA_ID]
    const secciones = resolverSecciones(encuesta)
    const valores = construirValoresIniciales(leerEsquemaJson(encuesta.esquema), {
      calificacion: 7,
      comentario: "Prueba borrador",
    })
    const borrador: RespuestaContrato = {
      id: "30000000-0000-4000-8000-000000000101",
      formulario_id: FORMULARIO_ENCUESTA_ID,
      version_id: VERSION_ENCUESTA_ID,
      estado: "borrador",
      datos: { calificacion: 7 },
      creado_por: "99999999-9999-4999-8999-999999999999",
      creado_en: "2026-11-30T10:00:00Z",
      actualizado_en: "2026-11-30T10:01:00Z",
    }

    const html = renderToStaticMarkup(
      <VistaRenderizadorFormulario
        formulario={formulario}
        version={encuesta}
        secciones={secciones}
        valoresEstaticos={valores}
        borradorGuardado={borrador}
        errorEnvio="Los datos de la respuesta no cumplen el esquema del formulario."
        erroresGenerales={["Revisa la sección de evaluación."]}
        errores={{
          calificacion: {
            type: "server",
            message: "Debe estar entre 1 y 5.",
          },
        }}
        manejarGuardarBorrador={() => {}}
      />,
    )

    expect(html).toContain("Encuesta de satisfacción")
    expect(html).toContain("¿Cómo evalúa la atención?")
    expect(html).toContain('placeholder="Ej. 5"')
    expect(html).toContain("Guardar borrador")
    expect(html).toContain("Borrador guardado correctamente.")
    expect(html).toContain("30000000-0000-4000-8000-000000000101")
    expect(html).toContain('aria-invalid="true"')
    expect(html).toContain('role="alert"')
    expect(html).toContain("Debe estar entre 1 y 5.")
    expect(html).toContain("Revisa la sección de evaluación.")
    expect(html).toContain("<fieldset")
    expect(html).toContain("<select")
    expect(html).toContain('type="date"')
    expect(html).toContain('type="checkbox"')
    expect(html).toContain("<textarea")
  })

  test("deshabilita controles y botones cuando la respuesta ya fue enviada (RN-FOR-04)", () => {
    const formulario = FORMULARIOS_SIMULADOS[FORMULARIO_ENCUESTA_ID]
    const encuesta = VERSIONES_SIMULADAS[VERSION_ENCUESTA_ID]
    const secciones = resolverSecciones(encuesta)
    const enviada: RespuestaContrato = {
      id: "30000000-0000-4000-8000-000000000202",
      formulario_id: FORMULARIO_ENCUESTA_ID,
      version_id: VERSION_ENCUESTA_ID,
      estado: "enviada",
      datos: { calificacion: 5 },
      hash_contenido: "sha256:abc",
      creado_por: "99999999-9999-4999-8999-999999999999",
      creado_en: "2026-11-30T10:00:00Z",
      actualizado_en: "2026-11-30T10:05:00Z",
      enviada_en: "2026-11-30T10:05:00Z",
    }

    const html = renderToStaticMarkup(
      <VistaRenderizadorFormulario
        formulario={formulario}
        version={encuesta}
        secciones={secciones}
        respuestaEnviada={enviada}
        manejarGuardarBorrador={() => {}}
      />,
    )

    expect(html).toContain("Respuesta enviada correctamente.")
    expect(html).toContain("30000000-0000-4000-8000-000000000202")
    expect(html).toContain("disabled")
  })

  test("permite inyectar widgets, clases y textos personalizados y renderiza estado inicial", () => {
    const formulario = FORMULARIOS_SIMULADOS[FORMULARIO_ENCUESTA_ID]
    const encuesta = VERSIONES_SIMULADAS[VERSION_ENCUESTA_ID]
    const secciones = resolverSecciones(encuesta)

    function WidgetEscalaPersonalizado({ id, nombre }: PropsWidgetCampo) {
      return <input id={id} name={nombre} data-widget="escala-personalizada" />
    }

    const html = renderToStaticMarkup(
      <VistaRenderizadorFormulario
        formulario={formulario}
        version={encuesta}
        secciones={secciones}
        className="contenedor-producto"
        clases={{ boton: "boton-producto", botonSecundario: "boton-borrador-producto" }}
        widgets={{ escala: WidgetEscalaPersonalizado }}
        textos={{ enviar: "Confirmar encuesta", guardarBorrador: "Guardar avance" }}
        manejarGuardarBorrador={() => {}}
      />,
    )

    expect(html).toContain("contenedor-producto")
    expect(html).toContain("boton-producto")
    expect(html).toContain("boton-borrador-producto")
    expect(html).toContain('data-widget="escala-personalizada"')
    expect(html).toContain("Confirmar encuesta")
    expect(html).toContain("Guardar avance")

    const htmlContenedor = renderToStaticMarkup(
      <RenderizadorFormulario
        urlBase={URL_BASE_PRUEBA}
        formularioId={FORMULARIO_ENCUESTA_ID}
        versionId={VERSION_ENCUESTA_ID}
      />,
    )
    expect(htmlContenedor).toContain("Cargando formulario...")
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
      leerEsquemaJson(encuesta.esquema),
    )

    expect(normalizados).toEqual({
      calificacion: 4,
      canal_atencion: "presencial",
      fecha_atencion: "2026-11-28",
      recomendaria: true,
    })
  })

  test("conserva campos sin sección y toma los valores iniciales del esquema y el borrador", () => {
    const version = {
      ...VERSIONES_SIMULADAS[VERSION_ENCUESTA_ID],
      esquema: {
        type: "object",
        required: ["cantidad"],
        properties: {
          cantidad: { type: "integer", default: 3 },
          correo: { type: "string", format: "email", title: "Correo del esquema" },
          confirmado: { type: "boolean", default: true },
          notas: { type: "string" },
        },
      },
      esquema_ui: {
        secciones: [
          { titulo: "Sin campos válidos", campos: ["borrado"] },
          { titulo: "Datos", campos: ["borrado", "cantidad", "correo"] },
        ],
        campos: {
          correo: { etiqueta: "Correo de contacto", ayuda: "Usa un correo vigente" },
        },
      },
    }
    const secciones = resolverSecciones(version)
    expect(
      secciones.map(({ titulo, campos }) => [titulo, campos.map(({ nombre }) => nombre)]),
    ).toEqual([
      ["Datos", ["cantidad", "correo"]],
      [undefined, ["confirmado", "notas"]],
    ])
    expect(secciones[0].campos[0]).toMatchObject({ obligatorio: true, tipo: "numero" })
    expect(secciones[0].campos[1]).toMatchObject({
      etiqueta: "Correo de contacto",
      descripcion: "Usa un correo vigente",
    })
    const esquema = leerEsquemaJson(version.esquema)
    expect(
      construirValoresIniciales(esquema, { cantidad: null, confirmado: false }),
    ).toEqual({
      cantidad: 3,
      correo: "",
      confirmado: false,
      notas: "",
    })
    expect(
      normalizarDatosEnvio(
        { cantidad: "no numérico", confirmado: 0, notas: null },
        esquema,
      ),
    ).toEqual({
      confirmado: false,
    })
    const html = renderToStaticMarkup(
      <VistaPreviaFormulario
        formulario={FORMULARIOS_SIMULADOS[FORMULARIO_ENCUESTA_ID]}
        version={version}
      />,
    )
    expect(html).toContain('type="email"')
    expect(html).toContain("Correo de contacto")
  })

  test("aplicarErroresServidor asigna errores 422 a campos visibles y agrupa errores generales", () => {
    const asignados: Record<string, string> = {}
    const errorApi = new ErrorRespuestaAPI({
      mensaje: "Los datos de la respuesta no cumplen el esquema del formulario.",
      estado: 422,
      erroresPorCampo: {
        calificacion: "Debe estar entre 1 y 5.",
        campo_oculto: "No es válido.",
      },
      erroresGenerales: ["Debe responder al menos un campo."],
    })

    const resultado = aplicarErroresServidor(
      errorApi,
      new Set(["calificacion", "comentario"]),
      (campo, mensaje) => {
        asignados[campo] = mensaje
      },
    )

    expect(asignados).toEqual({ calificacion: "Debe estar entre 1 y 5." })
    expect(resultado.erroresAplicados).toEqual({
      calificacion: "Debe estar entre 1 y 5.",
    })
    expect(resultado.erroresGenerales).toEqual([
      "Debe responder al menos un campo.",
      "campo_oculto: No es válido.",
    ])

    const generico = aplicarErroresServidor(
      new Error("Falla de red"),
      new Set(["calificacion"]),
      () => {},
    )
    expect(generico.mensajeGeneral).toBe("Falla de red")
  })

  test("flujo HTTP completo: cargar versión, guardar borrador (POST -> PUT), recibir 422 por campo y enviar", async () => {
    const { formulario, version } = await obtenerVersionFormulario(
      URL_BASE_PRUEBA,
      FORMULARIO_ENCUESTA_ID,
      VERSION_ENCUESTA_ID,
    )
    expect(formulario?.nombre).toBe("Encuesta de satisfacción")
    expect(version.id).toBe(VERSION_ENCUESTA_ID)

    // 1. Guardar primer borrador parcial -> POST /api/respuestas (201).
    const borrador1 = await guardarBorradorRespuesta(URL_BASE_PRUEBA, {
      formularioId: FORMULARIO_ENCUESTA_ID,
      versionId: VERSION_ENCUESTA_ID,
      datos: { calificacion: 9 },
    })
    expect(borrador1.estado).toBe("borrador")
    expect(borrador1.datos).toEqual({ calificacion: 9 })

    // 2. Actualizar el mismo borrador -> PUT /api/respuestas/{id} (200).
    const borrador2 = await guardarBorradorRespuesta(URL_BASE_PRUEBA, {
      respuestaId: borrador1.id,
      formularioId: FORMULARIO_ENCUESTA_ID,
      versionId: VERSION_ENCUESTA_ID,
      datos: { calificacion: 9, canal_atencion: "presencial" },
    })
    expect(borrador2.id).toBe(borrador1.id)
    expect(borrador2.datos).toEqual({ calificacion: 9, canal_atencion: "presencial" })

    const recuperado = await obtenerRespuesta(URL_BASE_PRUEBA, borrador1.id)
    expect(recuperado.id).toBe(borrador1.id)

    // 3. Intentar enviar con datos inválidos -> 422 RFC 9457 con error por campo.
    let errorCapturado: unknown
    try {
      await enviarRespuestaDefinitiva(URL_BASE_PRUEBA, {
        respuestaId: borrador1.id,
        formularioId: FORMULARIO_ENCUESTA_ID,
        versionId: VERSION_ENCUESTA_ID,
        datos: { calificacion: 9, canal_atencion: "presencial" },
      })
    } catch (err) {
      errorCapturado = err
    }

    expect(errorCapturado).toBeInstanceOf(ErrorRespuestaAPI)
    const err422 = errorCapturado as ErrorRespuestaAPI
    expect(err422.estado).toBe(422)
    expect(err422.respuestaId).toBe(borrador1.id)
    expect(err422.erroresPorCampo.calificacion).toContain("1 y 5")
    expect(err422.erroresPorCampo.fecha_atencion).toContain("obligatorio")

    // 4. Corregir y enviar definitivamente -> POST /api/respuestas/{id}/enviar (200).
    const enviada = await enviarRespuestaDefinitiva(URL_BASE_PRUEBA, {
      respuestaId: borrador1.id,
      formularioId: FORMULARIO_ENCUESTA_ID,
      versionId: VERSION_ENCUESTA_ID,
      datos: {
        calificacion: 5,
        canal_atencion: "presencial",
        fecha_atencion: "2026-11-30",
        recomendaria: true,
      },
    })
    expect(enviada.estado).toBe("enviada")
    expect(enviada.enviada_en).toBeTruthy()
    expect(enviada.hash_contenido).toBeTruthy()

    // 5. Intentar editar borrador ya enviado -> 409 Conflict (RN-FOR-04).
    await expect(
      guardarBorradorRespuesta(URL_BASE_PRUEBA, {
        respuestaId: borrador1.id,
        formularioId: FORMULARIO_ENCUESTA_ID,
        versionId: VERSION_ENCUESTA_ID,
        datos: { calificacion: 1 },
      }),
    ).rejects.toMatchObject({ estado: 409 })
  })

  test("envío directo sin borrador previo conserva respuestaId si el servidor devuelve 422", async () => {
    let errorCapturado: unknown
    try {
      await enviarRespuestaDefinitiva(URL_BASE_PRUEBA, {
        formularioId: FORMULARIO_CONSENTIMIENTO_ID,
        versionId: VERSION_CONSENTIMIENTO_ID,
        datos: {
          nombre_participante: "Persona de prueba",
          acepta_terminos: false,
          fecha_aceptacion: "2026-11-30",
        },
      })
    } catch (err) {
      errorCapturado = err
    }

    expect(errorCapturado).toBeInstanceOf(ErrorRespuestaAPI)
    const err422 = errorCapturado as ErrorRespuestaAPI
    expect(err422.estado).toBe(422)
    expect(err422.respuestaId).toBeTruthy()
    expect(err422.erroresPorCampo.acepta_terminos).toContain("aceptar los términos")
  })

  test("propaga errores 401/403/404 del servidor sin depender de storage del navegador", async () => {
    servidorMsw.use(
      http.get("*/api/formularios/:id/versiones/:version_id", () => {
        return HttpResponse.json(
          {
            type: "about:blank",
            title: "Unauthorized",
            status: 401,
            detail: "Se requiere una sesión válida en cookie.",
          },
          { status: 401, headers: { "Content-Type": "application/problem+json" } },
        )
      }),
    )

    await expect(
      obtenerVersionFormulario(
        URL_BASE_PRUEBA,
        FORMULARIO_ENCUESTA_ID,
        VERSION_ENCUESTA_ID,
      ),
    ).rejects.toMatchObject({
      estado: 401,
      message: "Se requiere una sesión válida en cookie.",
    })

    await expect(
      obtenerRespuesta(URL_BASE_PRUEBA, "30000000-0000-4000-8000-999999999999"),
    ).rejects.toMatchObject({ estado: 404 })
  })

  test("los datos simulados de demostración son genéricos y no contienen productos reales", () => {
    const serializado = JSON.stringify(LISTA_FORMULARIOS_DEMO).toLowerCase()
    for (const prohibido of ["inverfit", "mad360", "gatica", "skinlaser", "to usach"]) {
      expect(serializado).not.toContain(prohibido)
    }
  })

  test("VistaPreviaFormulario renderiza campos del esquema sin llamar a la API", () => {
    const encuesta = VERSIONES_SIMULADAS[VERSION_ENCUESTA_ID]
    const html = renderToStaticMarkup(
      <VistaPreviaFormulario
        formulario={FORMULARIOS_SIMULADOS[FORMULARIO_ENCUESTA_ID]}
        version={encuesta}
      />,
    )
    expect(html).toContain("Encuesta de satisfacción")
    expect(html).toContain("¿Cómo evalúa la atención?")
    expect(html).toContain("Vista previa (sin envío)")

    const htmlVacio = renderToStaticMarkup(
      <VistaPreviaFormulario
        version={{
          ...encuesta,
          esquema: { type: "object", properties: {} },
          esquema_ui: {},
        }}
      />,
    )
    expect(htmlVacio).toContain("Vista previa (sin envío)")
    expect(htmlVacio).not.toContain("<fieldset")
  })
})
