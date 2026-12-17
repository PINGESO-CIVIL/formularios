# SonarQube del Hito 2

La [medición actualizada de `main`](cobertura-main.md) incluye la cobertura
global ampliada y el Quality Gate sobre el commit `974174e`.

El **Quality Gate pasó** el 17 de diciembre de 2026 a las 18:20 (hora de Santiago).
El análisis se ejecutó en Docker con SonarQube Community Build `26.11.0.134175`,
en el proyecto `formularios` con el Quality Gate `DAS Hito 2 local`.

- Commit analizado, correspondiente al [tag `hito-2`](https://github.com/PINGESO-CIVIL/formularios/releases/tag/hito-2)
  [`f22f267bd495471d8805bc41fd44d8bce47cf49d`](https://github.com/PINGESO-CIVIL/formularios/commit/f22f267bd495471d8805bc41fd44d8bce47cf49d).
- Referencia de código nuevo [tag `hito-1`](https://github.com/PINGESO-CIVIL/formularios/releases/tag/hito-1),
  commit `df86135d1278aa21267be141d3ae9a526c9a04e7`.
- ID del análisis `f2fbaf7b-3b03-493e-830c-285d44d33367`.
- ID del análisis de referencia `13a9404d-b284-40dc-9a88-8e032841f5cc`.

## Quality Gate sobre código nuevo

| Condición del DAS           | Resultado                                        |
| --------------------------- | ------------------------------------------------ |
| 0 bugs                      | 0                                                |
| 0 vulnerabilidades          | 0                                                |
| 100 % de hotspots revisados | 0 hotspots nuevos. No hubo hotspots que revisar. |
| Duplicación < 3 %           | 1,56 %                                           |
| Cobertura ≥ 60 %            | 68,1 %                                           |

SonarQube registró 10.441 líneas nuevas o modificadas, con 1.677 líneas sujetas
a cobertura. La cobertura global fue de 71,7 %.

![Panel de SonarQube con la fecha del análisis, el SHA f22f267 y el Quality Gate aprobado](sonarqube-hito-2.png)

## Pruebas y reportes importados

La ejecución usó el Compose de SonarQube del tag `hito-2`. El escáner registró
el SHA como revisión SCM y versión del proyecto.

- **API.** Los E2E de formularios, respuestas, salud y control de acceso pasaron
  contra PostgreSQL real con el binario compilado con `go build -cover`. Los
  flujos de formularios y respuestas se ejecutaron en `America/Santiago`,
  `UTC` y `Pacific/Auckland`. Go informó 73,8 % de cobertura de sentencias.
  SonarQube importó `apps/api/coverage.out`.
- **Web.** SonarQube importó el reporte de cobertura de Vitest en
  `apps/web/coverage/lcov.info`.

El análisis queda disponible en el [panel local de SonarQube](http://127.0.0.1:9000/summary/new_code?id=formularios).

## Entrega

Este informe acompaña la [release `hito-2`](https://github.com/PINGESO-CIVIL/formularios/releases/tag/hito-2)
y el [issue de entrega #31](https://github.com/PINGESO-CIVIL/formularios/issues/31).
Los escaneos de CI, la prueba de Lefthook y la protección de `main` están en la
[evidencia de seguridad del Hito 2](seguridad-hito-2.md).
