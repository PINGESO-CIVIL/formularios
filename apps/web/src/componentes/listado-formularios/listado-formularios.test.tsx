import { renderToStaticMarkup } from "react-dom/server"
import { http, HttpResponse } from "msw"
import { setupServer } from "msw/node"
import { afterAll, afterEach, beforeAll, describe, expect, test } from "vitest"
import {
  ErrorRespuestaAPI,
  PERMISO_FORMULARIOS_ADMINISTRAR,
  PERMISO_RESPUESTAS_OPERAR,
  type FormularioContrato,
} from "@/api/cliente"
import { ListadoFormularios, VistaListadoFormularios } from "./listado-formularios"
import {
  archivarFormularioAPI,
  crearBorradorVersionAPI,
  listarFormularios,
} from "./listado-formularios.api"
import {
  calcularPaginacion,
  extraerMensajeErrorAccion,
  resolverPermisosListadoFormularios,
} from "./use-listado-formularios"

const URL_BASE = "http://api.local"

const FORMULARIOS_BASE: FormularioContrato[] = [
  {
    id: "10000000-0000-4000-8000-000000000001",
    nombre: "Encuesta de satisfacción",
    descripcion: "Evaluación de atención",
    categoria: "encuesta",
    etiquetas: ["atencion"],
    estado: "activo",
    respuesta_unica: false,
    creado_por: "99999999-9999-4999-8999-999999999999",
    creado_en: "2026-11-18T09:00:00Z",
    actualizado_en: "2026-11-18T09:00:00Z",
    version_vigente: {
      id: "20000000-0000-4000-8000-000000000001",
      numero: 1,
      publicada_en: "2026-11-18T10:00:00Z",
    },
  },
  {
    id: "10000000-0000-4000-8000-000000000002",
    nombre: "Checklist de equipo",
    descripcion: "Revisión técnica",
    categoria: "checklist",
    etiquetas: [],
    estado: "activo",
    respuesta_unica: false,
    creado_por: "99999999-9999-4999-8999-999999999999",
    creado_en: "2026-11-19T09:00:00Z",
    actualizado_en: "2026-11-19T09:00:00Z",
    version_vigente: {
      id: "20000000-0000-4000-8000-000000000002",
      numero: 2,
      publicada_en: "2026-11-19T10:00:00Z",
    },
  },
  {
    id: "10000000-0000-4000-8000-000000000004",
    nombre: "Ficha archivada 2025",
    descripcion: "Histórica",
    categoria: "ficha",
    etiquetas: [],
    estado: "archivado",
    respuesta_unica: false,
    creado_por: "99999999-9999-4999-8999-999999999999",
    creado_en: "2026-11-10T09:00:00Z",
    actualizado_en: "2026-11-10T09:00:00Z",
  },
]

const servidor = setupServer(
  http.get(`${URL_BASE}/api/formularios`, ({ request }) => {
    const url = new URL(request.url)
    const filtroEstado = url.searchParams.get("estado") ?? ""
    const busqueda = (url.searchParams.get("busqueda") ?? "").toLowerCase()
    const limite = Number(url.searchParams.get("limite") ?? "20")
    const desplazamiento = Number(url.searchParams.get("desplazamiento") ?? "0")

    const filtrados = FORMULARIOS_BASE.filter((item) => {
      if (filtroEstado && item.estado !== filtroEstado) return false
      if (busqueda && !item.nombre.toLowerCase().includes(busqueda)) return false
      return true
    })

    return HttpResponse.json({
      elementos: filtrados.slice(desplazamiento, desplazamiento + limite),
      total: filtrados.length,
      limite,
      desplazamiento,
    })
  }),
  http.post(`${URL_BASE}/api/formularios/:id/archivar`, ({ params }) => {
    const encontrado = FORMULARIOS_BASE.find((f) => f.id === String(params.id))
    if (!encontrado) {
      return HttpResponse.json(
        { status: 404, detail: "El formulario solicitado no existe." },
        { status: 404, headers: { "Content-Type": "application/problem+json" } },
      )
    }
    return HttpResponse.json({ ...encontrado, estado: "archivado" })
  }),
  http.post(`${URL_BASE}/api/formularios/:id/versiones`, ({ params }) => {
    return HttpResponse.json(
      {
        id: "20000000-0000-4000-8000-000000000099",
        formulario_id: String(params.id),
        numero: 3,
        estado: "borrador",
        esquema: { type: "object", properties: {} },
        esquema_ui: {},
        notas: "",
        creado_por: "99999999-9999-4999-8999-999999999999",
        creado_en: "2026-12-01T00:00:00Z",
      },
      { status: 201 },
    )
  }),
)

beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }))
afterEach(() => servidor.resetHandlers())
afterAll(() => servidor.close())

describe("listado-formularios (issue #15)", () => {
  test("consulta paginada, filtro por estado, búsqueda, archivar y nuevo borrador vía .api.ts", async () => {
    const pagina1 = await listarFormularios(URL_BASE, {
      limite: 2,
      desplazamiento: 0,
    })
    expect(pagina1.total).toBe(3)
    expect(pagina1.elementos).toHaveLength(2)

    const pagina2 = await listarFormularios(URL_BASE, {
      limite: 2,
      desplazamiento: 2,
    })
    expect(pagina2.elementos).toHaveLength(1)
    expect(pagina2.elementos?.[0]?.nombre).toBe("Ficha archivada 2025")

    const soloArchivados = await listarFormularios(URL_BASE, {
      estado: "archivado",
      limite: 10,
      desplazamiento: 0,
    })
    expect(soloArchivados.total).toBe(1)
    expect(soloArchivados.elementos?.[0]?.estado).toBe("archivado")

    const porNombre = await listarFormularios(URL_BASE, {
      busqueda: "checklist",
      limite: 10,
      desplazamiento: 0,
    })
    expect(porNombre.total).toBe(1)

    const archivado = await archivarFormularioAPI(URL_BASE, FORMULARIOS_BASE[0].id)
    expect(archivado.estado).toBe("archivado")

    const borrador = await crearBorradorVersionAPI(URL_BASE, FORMULARIOS_BASE[0].id)
    expect(borrador.estado).toBe("borrador")
    expect(borrador.numero).toBe(3)
  })

  test("propaga ErrorRespuestaAPI ante 401/403/404", async () => {
    servidor.use(
      http.get(`${URL_BASE}/api/formularios`, () =>
        HttpResponse.json(
          { status: 401, detail: "Sesión expirada." },
          { status: 401, headers: { "Content-Type": "application/problem+json" } },
        ),
      ),
    )

    await expect(
      listarFormularios(URL_BASE, { limite: 10, desplazamiento: 0 }),
    ).rejects.toSatisfy(
      (err: unknown) => err instanceof ErrorRespuestaAPI && err.estado === 401,
    )

    await expect(
      archivarFormularioAPI(URL_BASE, "10000000-0000-4000-8000-0000000000ff"),
    ).rejects.toSatisfy(
      (err: unknown) => err instanceof ErrorRespuestaAPI && err.estado === 404,
    )
  })

  test("renderiza acciones según permisos recibidos por props y oculta mutaciones sin permiso", () => {
    const htmlSinPermisos = renderToStaticMarkup(
      <VistaListadoFormularios
        elementos={FORMULARIOS_BASE}
        total={3}
        limite={2}
        desplazamiento={0}
        estado=""
        busqueda=""
        puedeAdministrar={false}
        puedeResponder={false}
        cargando={false}
        errorCarga={null}
        errorAccion={null}
        mensajeEstado={null}
        archivandoId={null}
        creandoBorradorId={null}
        tieneAnterior={false}
        tieneSiguiente={true}
        cambiarEstado={() => {}}
        cambiarBusqueda={() => {}}
        paginaAnterior={() => {}}
        paginaSiguiente={() => {}}
        reintentar={() => {}}
        archivar={() => {}}
        crearBorrador={() => {}}
        alCrear={() => {}}
        alResponder={() => {}}
        alEditarVersion={() => {}}
      />,
    )
    expect(htmlSinPermisos).toContain("Encuesta de satisfacción")
    expect(htmlSinPermisos).toContain("Mostrando 1–2 de 3")
    expect(htmlSinPermisos).not.toContain("Nuevo formulario")
    expect(htmlSinPermisos).not.toContain("Responder")
    expect(htmlSinPermisos).not.toContain("Archivar")

    const htmlAdminYOperador = renderToStaticMarkup(
      <VistaListadoFormularios
        elementos={FORMULARIOS_BASE}
        total={3}
        limite={10}
        desplazamiento={0}
        estado=""
        busqueda=""
        puedeAdministrar={true}
        puedeResponder={true}
        cargando={false}
        errorCarga={null}
        errorAccion={null}
        mensajeEstado="Formulario archivado"
        archivandoId={null}
        creandoBorradorId={null}
        tieneAnterior={false}
        tieneSiguiente={false}
        cambiarEstado={() => {}}
        cambiarBusqueda={() => {}}
        paginaAnterior={() => {}}
        paginaSiguiente={() => {}}
        reintentar={() => {}}
        archivar={() => {}}
        crearBorrador={() => {}}
        alCrear={() => {}}
        alResponder={() => {}}
        alEditarVersion={() => {}}
        alCrearBorrador={() => {}}
      />,
    )
    expect(htmlAdminYOperador).toContain("Nuevo formulario")
    expect(htmlAdminYOperador).toContain("Responder")
    expect(htmlAdminYOperador).toContain("Editar versión")
    expect(htmlAdminYOperador).toContain("Nuevo borrador")
    expect(htmlAdminYOperador).toContain("Archivar")
    expect(htmlAdminYOperador).toContain("Formulario archivado")

    // El contenedor autocontenido se monta sin router ni estado global.
    const htmlContenedor = renderToStaticMarkup(
      <ListadoFormularios
        urlBase={URL_BASE}
        permisos={[PERMISO_FORMULARIOS_ADMINISTRAR, PERMISO_RESPUESTAS_OPERAR]}
      />,
    )
    expect(htmlContenedor).toContain("Cargando formularios...")
  })

  test("helpers puros de permisos, paginación y errores del hook", () => {
    expect(resolverPermisosListadoFormularios([])).toEqual({
      puedeAdministrar: false,
      puedeResponder: false,
    })
    expect(
      resolverPermisosListadoFormularios([
        PERMISO_FORMULARIOS_ADMINISTRAR,
        PERMISO_RESPUESTAS_OPERAR,
      ]),
    ).toEqual({
      puedeAdministrar: true,
      puedeResponder: true,
    })

    expect(calcularPaginacion(25, 10, 0)).toEqual({
      limite: 10,
      tieneAnterior: false,
      tieneSiguiente: true,
      anteriorDesplazamiento: 0,
      siguienteDesplazamiento: 10,
    })
    expect(calcularPaginacion(25, 200, 10)).toEqual({
      limite: 100,
      tieneAnterior: true,
      tieneSiguiente: false,
      anteriorDesplazamiento: 0,
      siguienteDesplazamiento: 10,
    })

    expect(
      extraerMensajeErrorAccion(
        new ErrorRespuestaAPI({ estado: 403, mensaje: "Prohibido" }),
        "Respaldo",
      ),
    ).toBe("Prohibido")
    expect(extraerMensajeErrorAccion("desconocido", "Respaldo")).toBe("Respaldo")
  })
})
