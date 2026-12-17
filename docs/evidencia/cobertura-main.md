# Cobertura de main para el Hito 2

La [medición con las pruebas nuevas](#medición-con-las-pruebas-nuevas)
alcanzó **80,6 % de cobertura global ampliada** sobre la misma base.

Pruebas ejecutadas el **17 de diciembre de 2026** sobre
[`974174e102979a50e1c3f5c6baf6eced5352ea0d`](https://github.com/PINGESO-CIVIL/formularios/commit/974174e102979a50e1c3f5c6baf6eced5352ea0d),
la punta de `origin/main` al iniciar la medición. Se usó SonarQube Community
`26.11.0.134175` en Docker. El [run de CI del mismo SHA](https://github.com/PINGESO-CIVIL/formularios/actions/runs/50079334673)
también pasó.

## Cobertura global ampliada

SonarQube midió **56,4 % global**, **55,5 % de líneas** y **62,2 % de ramas** en el
código instrumentable de `apps/api` y `apps/web`, con las exclusiones de
cobertura del DAS desactivadas. El Quality Gate del Hito 2 se verifica en el
análisis oficial de más abajo.

| Componente      | Cobertura SonarQube |  Líneas cubiertas | Condiciones cubiertas |
| --------------- | ------------------: | ----------------: | --------------------: |
| API Go          |              53,2 % |     2.558 / 4.804 |                     — |
| Frontend JS/TS  |              63,6 % |       723 / 1.117 |             587 / 944 |
| Servidor web Go |              64,0 % |           32 / 50 |                     — |
| **Total**       |          **56,4 %** | **3.313 / 5.971** |         **587 / 944** |

La medición incorpora los puntos de entrada, repositorios, clientes generados,
componentes UI, mocks y servidor web. Los archivos de pruebas, dependencias
instaladas y artefactos de compilación quedan fuera del denominador. Las
migraciones SQL se ejecutaron con PostgreSQL real. SQL, scripts shell y archivos
de infraestructura quedan fuera de la instrumentación de Go y Vitest.

- **API Go:** pasaron `go test -count=1 -coverpkg=./... -covermode=atomic ./...`
  y los E2E de `scripts/cobertura-api.sh` contra PostgreSQL 17.11. El perfil
  combinado cuenta cada bloque ejecutado una vez y da **42,0 % de sentencias**
  en Go para todo el módulo.
- **Frontend:** pasaron **34 pruebas de Vitest** en ocho archivos. El LCOV
  ampliado incluye `src/**/*.{ts,tsx}`, `public/**/*.js` y la configuración TS.
  Pasaron además **2 pruebas de Playwright**, en Chromium de escritorio y móvil.
  El porcentaje web usa el LCOV de Vitest.
- **Servidor web:** pasaron sus pruebas Go. El perfil da **68,2 % de sentencias**
  y SonarQube registra **64,0 % de líneas**.

Análisis de las **18:54** (Santiago), ID `b81c03eb-a67a-477b-915c-8014a0b03d4f`,
en el proyecto local `formularios-cobertura-completa`.

![SonarQube con el SHA, fecha y cobertura global ampliada](sonarqube-main-completa.png)

## Quality Gate del DAS

El análisis del proyecto `formularios` con la configuración del repositorio
dio **71,9 % de cobertura global** y **68,4 % en código nuevo** desde `hito-1`.
El **Quality Gate pasó**, con 0 bugs, 0 vulnerabilidades, 0 hotspots nuevos y
1,52 % de duplicación en código nuevo.

Se ejecutó con `docker compose -f docker-compose.sonar.yaml run --build --rm analisis`
y se registró el SHA como versión y revisión de SonarQube. El escaneo oficial
importó el perfil de los E2E Go, que obtuvo 74,1 % de sentencias instrumentadas,
y el LCOV de Vitest en el alcance definido por `sonar-project.properties`.

Análisis de las **18:51** (Santiago), ID `4bda19ad-6235-4d82-9bfd-20bc056ffccf`.

![SonarQube con el SHA, fecha y cobertura en código nuevo del DAS](sonarqube-main-das.png)

El [informe de la release del Hito 2](sonarqube-hito-2.md) corresponde al
tag `hito-2`, commit `f22f267`.

## Medición con las pruebas nuevas

Medición del **17 de diciembre de 2026** sobre `974174e`, con los cambios locales
de pruebas de `docs/evidencia-final-hito-2`. SonarQube registró la versión
`pruebas-80-sobre-974174e-ac98c87b0a9b`. Se aplicó el mismo alcance de cobertura
ampliada que en la medición inicial.

| Métrica                   | Inicial | Con las pruebas nuevas |
| ------------------------- | ------: | ---------------------: |
| Cobertura global ampliada |  56,4 % |             **80,6 %** |
| Cobertura de líneas       |  55,5 % | 81,9 % (4.889 / 5.971) |
| Cobertura de ramas        |  62,2 % |     72,4 % (683 / 944) |
| API Go                    |  53,2 % |                 84,5 % |
| Frontend JS/TS            |  63,6 % |                 71,8 % |
| Servidor web Go           |  64,0 % |                 64,0 % |

- El [cliente generado de Usuarios y Roles](../../apps/api/internal/externos/usuariosroles/contrato_test.go)
  pasó las pruebas de sus 24 operaciones contra el OpenAPI local, incluyendo
  respuestas tipadas, JSON inválido y fallas del transporte simulado.
- Las [pruebas del mock MSW](../../apps/web/src/mocks/handlers.test.ts) cubren
  listado y filtrado, publicación de versiones, errores de validación e
  inmutabilidad tras el envío. El
  [renderizador](../../apps/web/src/componentes/renderizador-formulario/renderizador-formulario.test.tsx)
  verifica que los campos sin sección y los datos del borrador se conserven.
- Pasaron Go con PostgreSQL, 38 pruebas de Vitest, 2 pruebas de Playwright en
  Chromium y las pruebas del servidor Go. También pasaron `pnpm verify`,
  `pnpm typecheck` y `pnpm codegen`, con los contratos generados sin diferencias.

El análisis ampliado se ejecutó a las **19:14** (Santiago), ID
`0673b2c6-c56a-4567-894b-503c8346380a`, en el proyecto `formularios-cobertura-80`.

![SonarQube con 80,6 % de cobertura global ampliada](sonarqube-cobertura-80.png)

El análisis del DAS se ejecutó a las **19:13** (Santiago), ID
`6eaa0122-b470-465e-bc7a-c9d7ca86bcf7`. El **Quality Gate pasó** con **72,6 %
global**, **68,5 % en código nuevo**, 0 bugs, 0 vulnerabilidades, 0 hotspots nuevos
y 1,44 % de duplicación en código nuevo.

![SonarQube con el Quality Gate del DAS y 68,5 % en código nuevo](sonarqube-cobertura-80-das.png)
