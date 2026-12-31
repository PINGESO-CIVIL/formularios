import { describe, expect, test } from "vitest"
import {
  ErrorRespuestaAPI,
  extraerCampoDesdePuntero,
  leerEsquemaJson,
  leerEsquemaUi,
  parsearErrorAPI,
} from "./cliente"

describe("cliente API y parseo de errores RFC 9457 (Hito 2)", () => {
  test("extrae nombres de campo desde punteros JSON RFC 6901 y rutas Huma", () => {
    expect(extraerCampoDesdePuntero("/datos/calificacion")).toBe("calificacion")
    expect(extraerCampoDesdePuntero("/datos/correo_contacto")).toBe("correo_contacto")
    expect(extraerCampoDesdePuntero("/datos/campo~1con~0barra")).toBe("campo/con~barra")
    expect(extraerCampoDesdePuntero("body.datos.rut")).toBe("rut")
    expect(extraerCampoDesdePuntero("/calificacion")).toBe("calificacion")

    expect(extraerCampoDesdePuntero("/datos")).toBeNull()
    expect(extraerCampoDesdePuntero("/formulario_id")).toBeNull()
    expect(extraerCampoDesdePuntero("/id")).toBeNull()
    expect(extraerCampoDesdePuntero("")).toBeNull()
    expect(extraerCampoDesdePuntero("sin-formato")).toBeNull()
  })

  test("conserva rutas distintas del esquema y su presentación en un 422", () => {
    const error = parsearErrorAPI(
      422,
      {
        errors: [
          { location: "/esquema/type", message: "Tipo inválido" },
          { location: "/esquema/properties/a~1b", message: "Campo inválido" },
          { location: "/esquema_ui/orden/1", message: "Campo repetido" },
        ],
      },
      "Esquema inválido",
    )
    expect(error.erroresPorCampo).toEqual({
      "/esquema/type": "Tipo inválido",
      "/esquema/properties/a~1b": "Campo inválido",
      "/esquema_ui/orden/1": "Campo repetido",
    })
    expect(extraerCampoDesdePuntero("/esquema")).toBe("/esquema")
    expect(extraerCampoDesdePuntero("/datos/esquema")).toBe("esquema")
  })

  test("parsea un 422 con errores por campo, errores generales y conserva respuestaId", () => {
    const err = parsearErrorAPI(
      422,
      {
        type: "about:blank",
        title: "Unprocessable Entity",
        status: 422,
        detail: "Los datos de la respuesta no cumplen el esquema del formulario.",
        errors: [
          {
            location: "/datos/calificacion",
            message: "Debe ser un número entero entre 1 y 5.",
            value: 7,
          },
          {
            location: "/datos/calificacion",
            message: "Valor fuera de rango.",
          },
          {
            location: "/datos/correo_contacto",
            message: "Debe tener un formato de correo electrónico válido.",
          },
          {
            location: "/datos",
            message: "Debe completar al menos una sección.",
          },
        ],
      },
      "Error genérico",
      "30000000-0000-4000-8000-000000000101",
    )

    expect(err).toBeInstanceOf(ErrorRespuestaAPI)
    expect(err.estado).toBe(422)
    expect(err.message).toBe(
      "Los datos de la respuesta no cumplen el esquema del formulario.",
    )
    expect(err.respuestaId).toBe("30000000-0000-4000-8000-000000000101")
    expect(err.erroresPorCampo).toEqual({
      calificacion: "Debe ser un número entero entre 1 y 5. Valor fuera de rango.",
      correo_contacto: "Debe tener un formato de correo electrónico válido.",
    })
    expect(err.erroresGenerales).toEqual(["Debe completar al menos una sección."])
  })

  test("genera mensajes de respaldo en español para 401, 403, 404, 409, 422 y 500", () => {
    expect(parsearErrorAPI(401, null, "respaldo").message).toContain("iniciar sesión")
    expect(parsearErrorAPI(403, null, "respaldo").message).toContain("permisos")
    expect(parsearErrorAPI(404, null, "respaldo").message).toContain("encontró")
    expect(parsearErrorAPI(409, null, "respaldo").message).toContain("enviada")
    expect(parsearErrorAPI(422, null, "respaldo").message).toContain("campos marcados")
    expect(parsearErrorAPI(500, null, "respaldo").message).toBe("respaldo")
  })

  test("leerEsquemaJson y leerEsquemaUi descartan entradas malformadas con seguridad", () => {
    const esquema = leerEsquemaJson({
      title: "Prueba",
      properties: {
        valido: {
          type: "string",
          title: "Nombre",
          description: "Ayuda",
          minLength: 1,
          maxLength: 50,
          default: "Ana",
        },
        invalido: { type: "object" },
        nulo: null,
      },
      required: ["valido", 123],
    })

    expect(Object.keys(esquema.properties)).toEqual(["valido"])
    expect(esquema.required).toEqual(["valido"])
    expect(esquema.properties.valido.default).toBe("Ana")

    const ui = leerEsquemaUi({
      orden: ["valido"],
      secciones: [{ titulo: "Única", campos: ["valido"] }, { sinTitulo: true }],
      campos: {
        valido: { widget: "texto", etiqueta: "Tu nombre", marcador: "Ej. Ana" },
        ignorado: "no-objeto",
      },
      widgets: { valido: "texto", invalido: 42 },
    })

    expect(ui.secciones).toHaveLength(1)
    expect(ui.campos?.valido?.marcador).toBe("Ej. Ana")
    expect(ui.widgets).toEqual({ valido: "texto" })
  })
})
