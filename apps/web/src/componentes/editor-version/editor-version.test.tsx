import { renderToStaticMarkup } from "react-dom/server"
import { http, HttpResponse } from "msw"
import { setupServer } from "msw/node"
import { afterAll, afterEach, beforeAll, describe, expect, test } from "vitest"
import {
  ErrorRespuestaAPI,
  PERMISO_FORMULARIOS_ADMINISTRAR,
  type FormularioContrato,
  type VersionFormularioContrato,
} from "@/api/cliente"
import { EditorVersion, VistaEditorVersion } from "./editor-version"
import {
  guardarVersionBorrador,
  obtenerVersionParaEditar,
  publicarVersionAPI,
} from "./editor-version.api"
import {
  calcularEstadoEdicion,
  ejecutarGuardadoVersion,
  ejecutarPublicacionVersion,
  extraerDetallesErrorEditor,
  formatearJsonLegible,
  parsearObjetoJson,
} from "./use-editor-version"

const URL_BASE = "http://api.local"
const FORM_ID = "10000000-0000-4000-8000-000000000001"
const VER_ID = "20000000-0000-4000-8000-000000000004"

const FORMULARIO: FormularioContrato = {
  id: FORM_ID,
  nombre: "Encuesta editable",
  descripcion: "Versión en borrador",
  categoria: "encuesta",
  etiquetas: [],
  estado: "activo",
  respuesta_unica: false,
  creado_por: "99999999-9999-4999-8999-999999999999",
  creado_en: "2026-11-18T09:00:00Z",
  actualizado_en: "2026-11-18T09:00:00Z",
}

function crearVersionBorrador(): VersionFormularioContrato {
  return {
    id: VER_ID,
    formulario_id: FORM_ID,
    numero: 2,
    estado: "borrador",
    notas: "Borrador inicial",
    creado_por: "99999999-9999-4999-8999-999999999999",
    creado_en: "2026-11-24T15:00:00Z",
    esquema: {
      $schema: "https://json-schema.org/draft/2020-12/schema",
      type: "object",
      properties: {
        calificacion: { type: "integer", title: "Calificación", minimum: 1, maximum: 5 },
      },
      required: ["calificacion"],
    },
    esquema_ui: { orden: ["calificacion"] },
  }
}

let versionActual = crearVersionBorrador()

const servidor = setupServer(
  http.get(`${URL_BASE}/api/formularios/${FORM_ID}`, () => HttpResponse.json(FORMULARIO)),
  http.get(`${URL_BASE}/api/formularios/${FORM_ID}/versiones/${VER_ID}`, () =>
    HttpResponse.json(versionActual),
  ),
  http.put(
    `${URL_BASE}/api/formularios/${FORM_ID}/versiones/${VER_ID}`,
    async ({ request }) => {
      const cuerpo = (await request.json()) as {
        esquema: Record<string, unknown>
        esquema_ui?: Record<string, unknown>
        notas?: string
      }
      if (cuerpo.esquema.type !== "object") {
        return HttpResponse.json(
          {
            type: "about:blank",
            title: "Unprocessable Entity",
            status: 422,
            detail: "El esquema del formulario no es válido.",
            errors: [
              {
                location: "/esquema/type",
                message: 'La raíz del esquema debe tener "type": "object".',
              },
            ],
          },
          { status: 422, headers: { "Content-Type": "application/problem+json" } },
        )
      }
      versionActual = {
        ...versionActual,
        esquema: cuerpo.esquema,
        esquema_ui: cuerpo.esquema_ui ?? {},
        notas: cuerpo.notas ?? "",
      }
      return HttpResponse.json(versionActual)
    },
  ),
  http.post(`${URL_BASE}/api/formularios/${FORM_ID}/versiones/${VER_ID}/publicar`, () => {
    if (versionActual.estado === "publicada") {
      return HttpResponse.json(
        { status: 409, detail: "La versión ya fue publicada y no puede modificarse." },
        { status: 409, headers: { "Content-Type": "application/problem+json" } },
      )
    }
    versionActual = {
      ...versionActual,
      estado: "publicada",
      publicada_por: "99999999-9999-4999-8999-999999999999",
      publicada_en: "2026-12-01T00:00:00Z",
    }
    return HttpResponse.json(versionActual)
  }),
)

beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }))
afterEach(() => {
  versionActual = crearVersionBorrador()
  servidor.resetHandlers()
})
afterAll(() => servidor.close())

describe("editor-version (issue #15)", () => {
  test("valida sintaxis JSON y exige objetos en la raíz", () => {
    expect(parsearObjetoJson('{"type":"object"}', "El esquema")).toEqual({
      valor: { type: "object" },
      error: null,
    })
    expect(parsearObjetoJson("[1,2]", "El esquema").error).toContain("objeto JSON")
    expect(parsearObjetoJson("{ roto", "El esquema").error).toContain("JSON válido")
  })

  test("carga, guarda borrador, rechaza 422 por esquema inválido y publica contra la API", async () => {
    const cargado = await obtenerVersionParaEditar(URL_BASE, FORM_ID, VER_ID)
    expect(cargado.formulario?.nombre).toBe("Encuesta editable")
    expect(cargado.version.estado).toBe("borrador")

    // Esquema inválido -> 422 con ErrorRespuestaAPI.
    await expect(
      guardarVersionBorrador(URL_BASE, FORM_ID, VER_ID, {
        esquema: { type: "array" },
        esquema_ui: {},
        notas: "Inválido",
      }),
    ).rejects.toSatisfy(
      (err: unknown) =>
        err instanceof ErrorRespuestaAPI &&
        err.estado === 422 &&
        extraerDetallesErrorEditor(err, "Respaldo").detalles.includes(
          '/esquema/type: La raíz del esquema debe tener "type": "object".',
        ),
    )

    // Guardado válido.
    const guardada = await guardarVersionBorrador(URL_BASE, FORM_ID, VER_ID, {
      esquema: {
        type: "object",
        properties: { comentario: { type: "string" } },
      },
      esquema_ui: { orden: ["comentario"] },
      notas: "Con comentario",
    })
    expect(guardada.notas).toBe("Con comentario")

    // Publicar deja la versión inmutable; un segundo intento da 409.
    const publicada = await publicarVersionAPI(URL_BASE, FORM_ID, VER_ID)
    expect(publicada.estado).toBe("publicada")

    await expect(publicarVersionAPI(URL_BASE, FORM_ID, VER_ID)).rejects.toSatisfy(
      (err: unknown) => err instanceof ErrorRespuestaAPI && err.estado === 409,
    )
  })

  test("renderiza el editor con vista previa inyectada por prop, modo publicada y solo lectura", () => {
    const borrador = crearVersionBorrador()
    const htmlEditable = renderToStaticMarkup(
      <VistaEditorVersion
        formulario={FORMULARIO}
        version={borrador}
        textoEsquema={JSON.stringify(borrador.esquema, null, 2)}
        textoEsquemaUi={JSON.stringify(borrador.esquema_ui, null, 2)}
        notas={borrador.notas}
        esquemaActual={borrador.esquema}
        esquemaUiActual={borrador.esquema_ui}
        errorJsonEsquema={null}
        errorJsonEsquemaUi={null}
        jsonValido={true}
        puedeAdministrar={true}
        esPublicada={false}
        soloLectura={false}
        guardando={false}
        publicando={false}
        errorServidor={null}
        erroresDetalle={[]}
        mensajeEstado={null}
        cambiarEsquema={() => {}}
        cambiarEsquemaUi={() => {}}
        cambiarNotas={() => {}}
        guardar={() => {}}
        publicar={() => {}}
        renderizarVistaPrevia={({ version }) => (
          <div>Vista previa personalizada v{version.numero}</div>
        )}
      />,
    )
    expect(htmlEditable).toContain("Encuesta editable")
    expect(htmlEditable).toContain("Vista previa personalizada v2")
    expect(htmlEditable).toContain("Guardar borrador")
    expect(htmlEditable).toContain("Publicar versión")

    // Sin permiso formularios:administrar muestra aviso de solo lectura.
    const htmlSoloLectura = renderToStaticMarkup(
      <VistaEditorVersion
        formulario={FORMULARIO}
        version={borrador}
        textoEsquema="{}"
        textoEsquemaUi="{}"
        notas=""
        esquemaActual={{}}
        esquemaUiActual={{}}
        errorJsonEsquema={null}
        errorJsonEsquemaUi={null}
        jsonValido={true}
        puedeAdministrar={false}
        esPublicada={false}
        soloLectura={true}
        guardando={false}
        publicando={false}
        errorServidor="El esquema del formulario no es válido."
        erroresDetalle={["/esquema/type: Debe ser object"]}
        mensajeEstado={null}
        cambiarEsquema={() => {}}
        cambiarEsquemaUi={() => {}}
        cambiarNotas={() => {}}
        guardar={() => {}}
        publicar={() => {}}
      />,
    )
    expect(htmlSoloLectura).toContain("formularios:administrar")
    expect(htmlSoloLectura).toContain("El esquema del formulario no es válido.")

    // Contenedor autocontenido se monta sin router ni estado global.
    const htmlContenedor = renderToStaticMarkup(
      <EditorVersion
        urlBase={URL_BASE}
        formularioId={FORM_ID}
        versionId={VER_ID}
        permisos={[PERMISO_FORMULARIOS_ADMINISTRAR]}
      />,
    )
    expect(htmlContenedor).toContain("Cargando versión para edición...")
  })

  test("helpers puros del editor: formato JSON, estado de edición y extracción de errores", () => {
    expect(formatearJsonLegible({ a: 1 })).toBe('{\n  "a": 1\n}')
    expect(formatearJsonLegible(undefined)).toBe("{}")

    const borrador = crearVersionBorrador()
    const publicada: VersionFormularioContrato = { ...borrador, estado: "publicada" }

    expect(calcularEstadoEdicion([PERMISO_FORMULARIOS_ADMINISTRAR], borrador)).toEqual({
      puedeAdministrar: true,
      esPublicada: false,
      soloLectura: false,
    })
    expect(calcularEstadoEdicion([PERMISO_FORMULARIOS_ADMINISTRAR], publicada)).toEqual({
      puedeAdministrar: true,
      esPublicada: true,
      soloLectura: true,
    })
    expect(calcularEstadoEdicion([], borrador)).toEqual({
      puedeAdministrar: false,
      esPublicada: false,
      soloLectura: true,
    })

    const errApi = new ErrorRespuestaAPI({
      estado: 422,
      mensaje: "Esquema inválido",
      erroresPorCampo: { "/esquema": "Profundidad excedida" },
      erroresGenerales: ["Revisar definición"],
    })
    expect(extraerDetallesErrorEditor(errApi, "Respaldo")).toEqual({
      mensaje: "Esquema inválido",
      detalles: ["/esquema: Profundidad excedida", "Revisar definición"],
    })
    expect(extraerDetallesErrorEditor(new Error("Fallo de red"), "Respaldo")).toEqual({
      mensaje: "Fallo de red",
      detalles: [],
    })
    expect(extraerDetallesErrorEditor(null, "Respaldo")).toEqual({
      mensaje: "Respaldo",
      detalles: [],
    })
  })

  test("ejecutarGuardadoVersion y ejecutarPublicacionVersion validan JSON y guardan cambios pendientes antes de publicar", async () => {
    await expect(
      ejecutarGuardadoVersion({
        urlBase: URL_BASE,
        formularioId: FORM_ID,
        versionId: VER_ID,
        esquema: null,
        esquemaUi: {},
        notas: "",
      }),
    ).rejects.toThrow("Corrige los errores de sintaxis JSON antes de guardar.")

    await expect(
      ejecutarPublicacionVersion({
        urlBase: URL_BASE,
        formularioId: FORM_ID,
        versionId: VER_ID,
        esquema: {},
        esquemaUi: null,
        notas: "",
      }),
    ).rejects.toThrow("Corrige los errores de sintaxis JSON antes de publicar.")

    const guardada = await ejecutarGuardadoVersion({
      urlBase: URL_BASE,
      formularioId: FORM_ID,
      versionId: VER_ID,
      esquema: { type: "object", properties: { nota: { type: "integer" } } },
      esquemaUi: {},
      notas: "Guardado previo",
    })
    expect(guardada.notas).toBe("Guardado previo")

    const publicada = await ejecutarPublicacionVersion({
      urlBase: URL_BASE,
      formularioId: FORM_ID,
      versionId: VER_ID,
      esquema: { type: "object", properties: { nota: { type: "integer" } } },
      esquemaUi: {},
      notas: "Cambios antes de publicar",
      hayCambios: true,
    })
    expect(publicada.estado).toBe("publicada")
    expect(publicada.notas).toBe("Cambios antes de publicar")
  })
})
