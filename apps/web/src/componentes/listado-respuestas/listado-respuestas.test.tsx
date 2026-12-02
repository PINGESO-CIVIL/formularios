import { renderToStaticMarkup } from "react-dom/server"
import { http, HttpResponse } from "msw"
import { setupServer } from "msw/node"
import { afterAll, afterEach, beforeAll, describe, expect, test } from "vitest"
import {
  ErrorRespuestaAPI,
  PERMISO_RESPUESTAS_ADMINISTRAR,
  PERMISO_RESPUESTAS_OPERAR,
  type RespuestaContrato,
} from "@/api/cliente"
import { ListadoRespuestas, VistaListadoRespuestas } from "./listado-respuestas"
import { listarRespuestasAPI } from "./listado-respuestas.api"
import { determinarAlcanceRespuestas } from "./use-listado-respuestas"

const URL_BASE = "http://api.local"

const RESPUESTAS_BASE: RespuestaContrato[] = [
  {
    id: "30000000-0000-4000-8000-000000000001",
    formulario_id: "10000000-0000-4000-8000-000000000001",
    version_id: "20000000-0000-4000-8000-000000000001",
    estado: "enviada",
    sujeto_tipo: "atencion",
    sujeto_id: "AT-001",
    datos: { calificacion: 5 },
    hash_contenido: "sha256:abc",
    creado_por: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
    creado_en: "2026-11-20T14:30:00Z",
    actualizado_en: "2026-11-20T14:35:00Z",
    enviada_en: "2026-11-20T14:35:00Z",
  },
  {
    id: "30000000-0000-4000-8000-000000000002",
    formulario_id: "10000000-0000-4000-8000-000000000001",
    version_id: "20000000-0000-4000-8000-000000000001",
    estado: "borrador",
    sujeto_tipo: "atencion",
    sujeto_id: "AT-002",
    datos: { calificacion: 3 },
    creado_por: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
    creado_en: "2026-11-21T10:00:00Z",
    actualizado_en: "2026-11-21T10:00:00Z",
  },
]

const servidor = setupServer(
  http.get(`${URL_BASE}/api/respuestas`, ({ request }) => {
    const url = new URL(request.url)
    const estado = url.searchParams.get("estado") ?? ""
    const limite = Number(url.searchParams.get("limite") ?? "20")
    const desplazamiento = Number(url.searchParams.get("desplazamiento") ?? "0")

    const filtradas = RESPUESTAS_BASE.filter((r) => !estado || r.estado === estado)
    return HttpResponse.json({
      elementos: filtradas.slice(desplazamiento, desplazamiento + limite),
      total: filtradas.length,
      limite,
      desplazamiento,
    })
  }),
)

beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }))
afterEach(() => servidor.resetHandlers())
afterAll(() => servidor.close())

describe("listado-respuestas (issue #15)", () => {
  test("determina el alcance según permisos (propias, todas o sin permiso)", () => {
    expect(determinarAlcanceRespuestas([])).toBe("sin_permiso")
    expect(determinarAlcanceRespuestas([PERMISO_RESPUESTAS_OPERAR])).toBe("propias")
    expect(determinarAlcanceRespuestas([PERMISO_RESPUESTAS_ADMINISTRAR])).toBe("todas")
    expect(
      determinarAlcanceRespuestas([
        PERMISO_RESPUESTAS_OPERAR,
        PERMISO_RESPUESTAS_ADMINISTRAR,
      ]),
    ).toBe("todas")
  })

  test("consulta paginada y filtrada por estado vía .api.ts y maneja 403", async () => {
    const pagina1 = await listarRespuestasAPI(URL_BASE, {
      limite: 1,
      desplazamiento: 0,
    })
    expect(pagina1.total).toBe(2)
    expect(pagina1.elementos).toHaveLength(1)

    const soloEnviadas = await listarRespuestasAPI(URL_BASE, {
      estado: "enviada",
      limite: 10,
      desplazamiento: 0,
    })
    expect(soloEnviadas.total).toBe(1)
    expect(soloEnviadas.elementos?.[0]?.sujeto_id).toBe("AT-001")

    servidor.use(
      http.get(`${URL_BASE}/api/respuestas`, () =>
        HttpResponse.json(
          { status: 403, detail: "Sin permisos suficientes." },
          { status: 403, headers: { "Content-Type": "application/problem+json" } },
        ),
      ),
    )

    await expect(
      listarRespuestasAPI(URL_BASE, { limite: 10, desplazamiento: 0 }),
    ).rejects.toSatisfy(
      (err: unknown) => err instanceof ErrorRespuestaAPI && err.estado === 403,
    )
  })

  test("renderiza vista propias vs todas (con columna Autor) y aviso sin permiso", () => {
    const htmlPropias = renderToStaticMarkup(
      <VistaListadoRespuestas
        alcance="propias"
        elementos={[RESPUESTAS_BASE[0]]}
        total={1}
        limite={10}
        desplazamiento={0}
        estado=""
        cargando={false}
        errorCarga={null}
        tieneAnterior={false}
        tieneSiguiente={false}
        cambiarEstado={() => {}}
        paginaAnterior={() => {}}
        paginaSiguiente={() => {}}
        reintentar={() => {}}
        alSeleccionar={() => {}}
      />,
    )
    expect(htmlPropias).toContain("Mis respuestas")
    expect(htmlPropias).not.toContain("Autor (sub)")
    expect(htmlPropias).toContain("AT-001")

    const htmlTodas = renderToStaticMarkup(
      <VistaListadoRespuestas
        alcance="todas"
        elementos={RESPUESTAS_BASE}
        total={2}
        limite={10}
        desplazamiento={0}
        estado=""
        cargando={false}
        errorCarga={null}
        tieneAnterior={false}
        tieneSiguiente={false}
        cambiarEstado={() => {}}
        paginaAnterior={() => {}}
        paginaSiguiente={() => {}}
        reintentar={() => {}}
        alSeleccionar={() => {}}
      />,
    )
    expect(htmlTodas).toContain("Todas las respuestas")
    expect(htmlTodas).toContain("Autor (sub)")
    expect(htmlTodas).toContain("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")

    const htmlSinPermiso = renderToStaticMarkup(
      <ListadoRespuestas urlBase={URL_BASE} permisos={[]} />,
    )
    expect(htmlSinPermiso).toContain("respuestas:operar o respuestas:administrar")
  })
})
