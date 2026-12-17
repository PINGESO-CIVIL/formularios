# Cobertura de main para el Hito 2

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
