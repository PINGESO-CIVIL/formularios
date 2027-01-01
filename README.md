# Motor de Formularios (PT4)

La API Go vive en `apps/api`. La app React para desarrollar los microcomponentes vive en `apps/web`. El contrato compartido está en `contracts/openapi.yaml`.

## Desarrollo local

Instala Go 1.26.12, Node 22.22.0, pnpm 10.13.1 y Gitleaks. Desde la raíz:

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

## Datos para la demo del Hito 3

Con PT6 en desarrollo y Formularios conectado a su JWKS, sigue la
[guía de preparación por API y pruebas de navegador](docs/demo-hito-3.md). El comando crea una encuesta
nueva y devuelve los UUID del formulario y de la versión publicada.

## Docker Compose

El Compose local activa MSW por defecto. Para probar la web contra el backend,
ejecuta `VITE_MOCKS=false docker compose up -d --build frontend`. La imagen web
construida directamente desde el Dockerfile usa la API real por defecto. Vite fija
el modo al compilar, así que debes reconstruir la imagen al cambiarlo.
En modo real, selecciona un formulario del listado o introduce sus UUID. Las
operaciones protegidas requieren una sesión válida.

`docker compose up -d --build` arranca PostgreSQL, aplica las migraciones y levanta la
API en `http://127.0.0.1:5141` y la web en `http://localhost:5140`. Si usas `.env`, completa
los valores de `.env.example` y conserva las credenciales con que inicializaste cualquier
volumen PostgreSQL existente.

`docker compose --profile dev up -d --build` también carga en PostgreSQL un formulario
publicado de ejemplo con una respuesta enviada (`apps/api/db/seed/demo.sql`). El servicio
`seed` termina al completar la carga y es seguro ejecutarlo varias veces. Revisa el
resultado con `docker compose --profile dev logs seed`. La API lee formularios, versiones y
respuestas desde PostgreSQL, así que el ejemplo aparece en sus listados.

## Pruebas y cobertura en CI

El job `calidad` verifica los tipos de TypeScript, ejecuta las pruebas de Go y Vitest
y genera los dos reportes del Hito 2. Los E2E ejecutan el binario compilado con
`go build -cover` y comprueban la conexión a un PostgreSQL de pruebas migrado antes
de guardar `apps/api/coverage.out`. Vitest guarda `apps/web/coverage/lcov.info`.

Para generar los reportes fuera de CI, ejecuta `pnpm test:cobertura` para la web.
En Linux, macOS o WSL, define `TEST_DATABASE_URL` con una base PostgreSQL de pruebas
ya migrada y ejecuta `pnpm test:e2e:api:cobertura` para Go.

## Análisis de SonarQube del Hito 2

El análisis de calidad (DAS §7) corre en un SonarQube local, sin instalar Go ni Node:

```sh
docker compose -f docker-compose.sonar.yaml run --build --rm analisis
```

Si el contenedor anterior `sonarqube-local` ocupa el puerto 9000, detenlo con
`docker stop sonarqube-local` antes de iniciar este Compose.

Compose abre SonarQube en `http://127.0.0.1:9000` y prepara su propia base PostgreSQL
para los E2E. El contenedor de análisis genera los mismos reportes que CI y los envía
al proyecto `formularios`. El proyecto y un token temporal se crean con la cuenta
admin local. Si cambiaste esa clave, define `SONAR_ADMIN_PASSWORD` en tu terminal
antes de ejecutar el comando.

Para registrar la evidencia del Hito 2, abre el [panel de SonarQube](http://127.0.0.1:9000/dashboard?id=formularios)
y revisa **New Code**. Si necesitas comparar contra `main`, registra primero un
análisis de ese commit en el mismo proyecto y úsalo como referencia de código nuevo.
[Configurar la referencia en SonarQube Community Build](https://docs.sonarsource.com/sonarqube-community-build/project-administration/adjusting-analysis/configuring-new-code-calculation).

Aplica al proyecto el Quality Gate del DAS con 0 bugs, 0 vulnerabilidades, 100 % de
hotspots revisados, duplicación menor al 3 % y cobertura de al menos 60 % en código
nuevo. Adjunta al PR el SHA, el resultado del Quality Gate y una captura de sus
condiciones. Las métricas globales que imprime el contenedor sirven como contexto.

Consulta el [resultado de SonarQube para el Hito 2](docs/evidencia/sonarqube-hito-2.md).

Para detener el ambiente de análisis, ejecuta
`docker compose -f docker-compose.sonar.yaml down`. Los datos de SonarQube quedan
en los volúmenes de Compose.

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
usuario.

La API acepta el JWT RS256 de Usuarios y Roles por `Authorization: Bearer` o por
la cookie `sesion`. Configura `AUTH_JWKS_URL` con su endpoint `/.well-known/jwks.json`.
La API verifica el emisor `pingeso-identidad`, la audiencia `pingeso`, la expiración
y el identificador de usuario. Las operaciones protegidas responden `401` por una
credencial inválida, `403` por permisos insuficientes y `503` si necesitan una llave
que el proveedor no puede entregar. Cada consulta al JWKS tiene un límite de 5 segundos.

### Permisos de Formularios en PT6

| Permiso                   | Operaciones                                                          |
| ------------------------- | -------------------------------------------------------------------- |
| `formularios:administrar` | Crear, modificar y archivar formularios, editar y publicar versiones |
| `respuestas:operar`       | Crear, editar, enviar y consultar respuestas propias                 |
| `respuestas:administrar`  | Listar y consultar respuestas de cualquier usuario                   |

Los administradores de PT6 pueden asignar estos permisos externos creando o
editando roles en `/api/roles`. En desarrollo, sirven también como
`permisos_extra` de `POST /api/dev/tokens`. La incorporación al catálogo como
permisos publicados depende de PT6 y queda registrada en la pregunta abierta 3.

Consulta [el DAS](docs/referencia/das.md) y [ADR-0004](docs/adr/ADR-0004-adopcion-das.md) para la estructura y los criterios del curso.
