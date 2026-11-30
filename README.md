# Motor de Formularios (PT4)

La API Go vive en `apps/api`. La app React para desarrollar los microcomponentes vive en `apps/web`. El contrato compartido está en `contracts/openapi.yaml`.

## Desarrollo local

Instala Go 1.26.11, Node 22.22.0, pnpm 10.13.1 y Gitleaks. Desde la raíz:

```sh
pnpm install --frozen-lockfile
pnpm exec lefthook install
pnpm typecheck
pnpm verify
pnpm test
pnpm test:api
pnpm test:e2e:api
```

Ejecuta `pnpm --filter @pingeso-civil/formularios-ui dev` para abrir la web. Con `VITE_MOCKS=true` la app inicia MSW en desarrollo. Para la API, levanta PostgreSQL con `docker compose up -d postgres` y ejecuta `make run` desde `apps/api`. La API expone salud en `/healthz`, disponibilidad en `/readyz` y métricas en `/metrics`.

## Docker Compose

`docker compose up -d --build` arranca PostgreSQL, aplica las migraciones y levanta la
API en `http://127.0.0.1:5141` y la web en `http://localhost:5140`. Si usas `.env`, completa
los valores de `.env.example` y conserva las credenciales con que inicializaste cualquier
volumen PostgreSQL existente.

`docker compose --profile dev up -d --build` también carga un formulario publicado de
ejemplo en PostgreSQL. El servicio `seed` termina al completar la carga y es seguro
ejecutarlo varias veces. Revisa el resultado con `docker compose --profile dev logs seed`.
La API del Hito 1 usa su propio catálogo simulado en memoria.

## Análisis de SonarQube

El análisis de calidad (DAS §7) corre en un SonarQube local, sin instalar Go ni Node:

```sh
docker compose -f docker-compose.sonar.yaml up --build analisis
```

El comando levanta SonarQube en `http://127.0.0.1:9000`, genera dentro de la imagen la
cobertura de la API (`go test`) y de la web (Vitest), analiza el repositorio con
`sonar-project.properties` e imprime el Quality Gate, los bugs, las vulnerabilidades, los
security hotspots, la duplicación y la cobertura. El detalle queda en
`http://127.0.0.1:9000/dashboard?id=formularios`. El proyecto y un token temporal se crean
solos con la cuenta admin local; si cambiaste esa clave en la web, antepón
`SONAR_ADMIN_PASSWORD=<clave>` al comando. Apaga SonarQube con
`docker compose -f docker-compose.sonar.yaml down` (agrega `-v` para borrar sus datos).
Necesita unos 3 GB de memoria y 6 GB de disco libres para Docker.

## Contrato de Usuarios y Roles (PT6)

La [copia del OpenAPI](contracts/externos/usuarios-roles.yaml) corresponde a la versión
`0.2.0` del [commit 2d5eccc de Usuarios y Roles](https://github.com/PINGESO-CIVIL/usuarios-roles/blob/2d5ecccfd0fd27415ffbd4d6dd017ed895d94fd1/contracts/openapi.yaml).
Para actualizarla, copia el contrato del proveedor y ejecuta `pnpm codegen:usuarios-roles`.
Esto genera el cliente Go y los tipos que consume el cliente TypeScript. `pnpm codegen`
también comprueba esta generación en CI.

Para probar el proveedor sin levantar Usuarios y Roles, ejecuta:

```sh
pnpm --filter @pingeso-civil/formularios-ui mock:usuarios-roles
```

Prism escucha en `http://127.0.0.1:4010`. Usa esa URL como base en
`usuariosroles.NewClientWithResponses` (Go) o `crearClienteUsuariosRoles` (TypeScript).
Por ejemplo, `curl http://127.0.0.1:4010/healthz` consulta el mock.
El mock genera respuestas según el contrato. No valida JWT ni inicia sesiones reales.
Los mocks de los endpoints de Formularios siguen disponibles mediante MSW.

En el contrato de Formularios, `x-permiso` documenta el permiso principal de cada
operación. Las dos lecturas de respuestas también publican `x-permiso-alternativo`
con `respuestas:administrar`, que amplía la lectura a respuestas de cualquier
usuario. H1 solo publica estos metadatos. El control efectivo de acceso corresponde a H2.

Consulta [el DAS](docs/referencia/das.md) y [ADR-0004](docs/adr/ADR-0004-adopcion-das.md) para la estructura y los criterios del curso.
