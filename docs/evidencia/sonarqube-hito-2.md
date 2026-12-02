# SonarQube del Hito 2

El **Quality Gate pasó** el 1 de diciembre de 2026 a las 22:41 (hora de Santiago).
El análisis se ejecutó en Docker con SonarQube Community Build `26.11.0.134175`,
en el proyecto `formularios` con el Quality Gate `DAS Hito 2 local`.

- Commit analizado de `dev-hito-2` [`64c6878c002bceb7d1ac3da324706ab1965acd20`](https://github.com/PINGESO-CIVIL/formularios/commit/64c6878c002bceb7d1ac3da324706ab1965acd20).
- Referencia de código nuevo [tag `hito-1`](https://github.com/PINGESO-CIVIL/formularios/releases/tag/hito-1),
  commit `df86135d1278aa21267be141d3ae9a526c9a04e7`.
- ID del análisis `73a4e222-94ee-4962-8903-cc0c94b336eb`.
- ID del análisis de referencia `13a9404d-b284-40dc-9a88-8e032841f5cc`.

## Quality Gate sobre código nuevo

| Condición del DAS           | Resultado                                        |
| --------------------------- | ------------------------------------------------ |
| 0 bugs                      | 0                                                |
| 0 vulnerabilidades          | 0                                                |
| 100 % de hotspots revisados | 0 hotspots nuevos. No hubo hotspots que revisar. |
| Duplicación < 3 %           | 0,16 %                                           |
| Cobertura ≥ 60 %            | 68,3 %                                           |

SonarQube registró 6.817 líneas nuevas o modificadas, con 1.256 líneas sujetas a
cobertura. La cobertura global fue de 72,0 %.

![Panel de código nuevo de SonarQube con el Quality Gate aprobado para el commit 64c6878](sonarqube-hito-2.png)

## Pruebas y reportes importados

- **API.** Los E2E de formularios, respuestas, salud y control de acceso pasaron
  contra PostgreSQL real con el binario compilado con `go build -cover`. Los
  flujos de formularios y respuestas se ejecutaron en `America/Santiago`,
  `UTC` y `Pacific/Auckland`. Go informó 74,1 % de cobertura de sentencias.
  SonarQube importó `apps/api/coverage.out`.
- **Web.** Vitest pasó las 16 pruebas e informó 78,38 % de cobertura de líneas.
  SonarQube importó `apps/web/coverage/lcov.info`.

El análisis queda disponible en el [panel local de SonarQube](http://127.0.0.1:9000/summary/new_code?id=formularios).

## Entrega

El [formato de entrega](../referencia/hitos-1-y-2.md#5-formato-de-entrega) pide
evidencia del Quality Gate para el commit que lleve el tag `hito-2` en `main`.
Enlaza el informe correspondiente desde la release y el
[issue de entrega #31](https://github.com/PINGESO-CIVIL/formularios/issues/31).
Si se etiqueta otro commit, ejecuta el análisis sobre ese commit y actualiza la
evidencia.
