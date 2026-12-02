import { readdirSync, readFileSync } from "node:fs"
import { dirname, join, resolve } from "node:path"
import { fileURLToPath } from "node:url"
import { describe, expect, it } from "vitest"

const DIR_COMPONENTES = dirname(fileURLToPath(import.meta.url))

function listarDirectoriosMicrocomponentes(): string[] {
  return readdirSync(DIR_COMPONENTES, { withFileTypes: true })
    .filter((entrada) => entrada.isDirectory())
    .map((entrada) => entrada.name)
    .sort()
}

function listarArchivosCodigo(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true })
    .filter(
      (entrada) =>
        entrada.isFile() &&
        (entrada.name.endsWith(".ts") || entrada.name.endsWith(".tsx")) &&
        !entrada.name.endsWith(".test.ts") &&
        !entrada.name.endsWith(".test.tsx"),
    )
    .map((entrada) => join(dir, entrada.name))
}

function extraerImports(codigo: string): string[] {
  const encontrados: string[] = []
  const patron = /(?:import|export)\s+(?:[^"'`]*?\s+from\s+)?["']([^"']+)["']/g
  for (const coincidencia of codigo.matchAll(patron)) {
    if (coincidencia[1]) {
      encontrados.push(coincidencia[1])
    }
  }
  return encontrados
}

/**
 * Criterio de aceptación Issue #15 (DAS §3):
 * Ningún microcomponente importa a otro microcomponente ni depende de rutas o estado global.
 */
describe("Aislamiento de microcomponentes (DAS §3, issue #15)", () => {
  const microcomponentes = listarDirectoriosMicrocomponentes()

  it("incluye los cuatro microcomponentes del Hito 2", () => {
    expect(microcomponentes).toEqual(
      expect.arrayContaining([
        "editor-version",
        "listado-formularios",
        "listado-respuestas",
        "renderizador-formulario",
      ]),
    )
  })

  for (const nombre of microcomponentes) {
    it(`${nombre} no importa otros microcomponentes, routers ni estado global`, () => {
      const carpeta = resolve(DIR_COMPONENTES, nombre)
      const archivos = listarArchivosCodigo(carpeta)
      expect(archivos.length).toBeGreaterThan(0)

      const otros = microcomponentes.filter((otro) => otro !== nombre)

      for (const archivo of archivos) {
        const codigo = readFileSync(archivo, "utf-8")
        const imports = extraerImports(codigo)

        for (const destino of imports) {
          for (const otro of otros) {
            expect(
              destino.includes(`componentes/${otro}`) || destino.includes(`../${otro}`),
              `${archivo} no debe importar el microcomponente ${otro} (${destino})`,
            ).toBe(false)
          }

          expect(
            /^(react-router|@tanstack\/react-router|wouter|redux|@reduxjs|zustand|recoil|jotai)/.test(
              destino,
            ),
            `${archivo} no debe depender de routers ni estado global (${destino})`,
          ).toBe(false)
        }

        expect(codigo, `${archivo} no debe depender de window.location`).not.toMatch(
          /\bwindow\.location\b/,
        )
        expect(codigo, `${archivo} no debe depender de window.history`).not.toMatch(
          /\bwindow\.history\b/,
        )
        expect(codigo, `${archivo} no debe usar localStorage/sessionStorage`).not.toMatch(
          /\b(localStorage|sessionStorage)\b/,
        )
      }
    })
  }
})
