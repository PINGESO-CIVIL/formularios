# Demo del Hito 3 — preparación por API y recorrido web

## Requisitos

Usa un entorno de desarrollo aislado con PostgreSQL migrado, Formularios y
PT6. PT6 debe ejecutar `API_ENV=dev` para habilitar `POST /api/dev/tokens`.
El `AUTH_JWKS_URL` de Formularios debe apuntar al JWKS de esa misma instancia.
Para la web, compila con `VITE_MOCKS=false`. El comando solo requiere Go y las
dos API accesibles desde el equipo que lo ejecuta.

## Crear una encuesta

Desde la raíz del repositorio, adapta los puertos locales si corresponde.

```sh
(
  cd apps/api || exit 1
  INTEGRACION_API_URL=http://127.0.0.1:5141 \
  INTEGRACION_PT6_URL=http://127.0.0.1:5161 \
  go run ./cmd/sembrar
)
```

Cada ejecución solicita a PT6 un token con `formularios:administrar`, crea un
formulario nuevo, crea el borrador y publica esa versión. El token permanece en
memoria. Las llamadas comparten un `X-Request-Id` y tienen un límite de 5 s por
petición. El comando no accede directamente a las bases de datos.

## Comprobar el resultado

1. Guarda `request_id`, `formulario_id` y `version_id`. Confirma que la última
   línea sea `estado=publicada`.
2. Abre la web en `http://localhost:5140` con una sesión de PT6 autorizada para
   responder (`respuestas:operar`). El comando no inicia sesión en el navegador.
3. Busca `Demo Hito 3` seguido del `request_id` en el listado, o introduce ambos
   UUID en el renderizador. Comprueba que aparezca el campo obligatorio
   «Comentario» y que admita entre 1 y 250 caracteres.

## Si se interrumpe el proceso

- Si PT6 responde 404, revisa el modo de desarrollo y la URL base sin `/api`.
- Si Formularios devuelve 401 o 403, comprueba el JWKS y el permiso de administración.
- Si falla una escritura, busca el nombre de la encuesta o usa los UUID ya
  impresos para revisar el estado en el listado antes de repetir. Una ejecución
  nueva crea otra encuesta. Los pasos previos confirmados se conservan.

## Recorrido de los cuatro microcomponentes

Usa una sesión de desarrollo con `formularios:administrar` y `respuestas:operar`.
El selector de permisos visuales solo controla los botones de la demo. La API
comprueba los permisos reales en cada operación. La aplicación no inicia sesión
por su cuenta.

1. Desde **Listado formularios**, pulsa **Nuevo formulario**, escribe un nombre
   reconocible y confirma con **Crear formulario**. El listado permite buscarlo
   por nombre aunque la base contenga encuestas de otras pruebas.
2. Elige **Nuevo borrador** en esa fila. **Ver versión publicada** abre una
   versión inmutable y sirve para inspeccionarla.
3. En **Esquema JSON**, escribe `{"type":"array","properties":{}}` y guarda.
   Comprueba que el editor señala `/esquema/type`. Sustituye el esquema por el
   siguiente y deja `{}` como esquema UI.

   ```json
   {
     "type": "object",
     "properties": { "comentario": { "type": "string", "title": "Comentario" } },
     "required": ["comentario"]
   }
   ```

4. Pulsa **Guardar borrador** y luego **Publicar versión**. Comprueba los dos
   mensajes de confirmación y que el editor pasa a solo lectura.
5. Abre **Renderizador** o busca la encuesta y pulsa **Responder**. Completa
   «Comentario», envía y comprueba la confirmación.
6. Abre **Listado respuestas**. Busca la respuesta por su UUID y comprueba el
   estado `enviada`.

### Repetir con Playwright

Usa una base de pruebas desechable. Cada perfil de navegador crea una encuesta
y una respuesta. La web debe servir la compilación sin MSW y reenviar `/api` a
Formularios. Usa el mismo nombre de host para la web y PT6 para que el navegador
envíe la cookie. En desarrollo local usa `localhost` para ambos.

Desde la raíz, configura las credenciales de una cuenta de lectura de PT6 sin
permiso para crear formularios. Consulta las [cuentas de prueba de PT6](https://github.com/PINGESO-CIVIL/usuarios-roles/blob/main/docs/jwt-de-prueba.md).
En Bash, ajusta los puertos si corresponde.

```bash
(
  export INTEGRACION_WEB_URL=http://localhost:5140
  export INTEGRACION_PT6_URL=http://localhost:5161
  export INTEGRACION_CORREO=usuario@dev.local
  read -rs -p 'Contraseña de prueba de PT6: ' INTEGRACION_CONTRASENA
  export INTEGRACION_CONTRASENA
  pnpm --filter @pingeso-civil/formularios-ui e2e
)
```

Sin `INTEGRACION_WEB_URL`, Playwright mantiene la prueba local de carga con Vite.
Con la URL configurada, ejecuta cuatro escenarios en Chromium de escritorio y
Chromium con emulación de Pixel 7. Requiere tener Chromium de Playwright instalado.

- Carga inicial y rechazo 401 sin sesión en dos pruebas independientes.
- Login por `POST /api/sesiones` con la cuenta de lectura. PT6 establece la cookie
  `sesion` con `HttpOnly`, `Secure` y `SameSite=Lax`. La web lista formularios y
  conserva el nombre escrito si el servidor rechaza la creación con 403.
- Flujo de escritura. En un contexto nuevo, Playwright coloca como cookie un JWT
  emitido por `POST /api/dev/tokens` con los dos permisos requeridos. Se comprueban
  el error de esquema, la publicación, el envío y el UUID de la respuesta listada.
  Esta prueba no verifica que el login de una cuenta normal otorgue esos permisos.

El recorrido cubre PT6 y Formularios. Para la entrega falta incorporar al consumidor
acordado, documentar el entorno integrado y ensayar el escenario de proveedor caído.
