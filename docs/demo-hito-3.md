# Demo del Hito 3 — preparación de datos por API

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

Esta preparación cubre PT6 y Formularios. La demostración con el consumidor y
la caída del proveedor requieren el entorno integrado.
