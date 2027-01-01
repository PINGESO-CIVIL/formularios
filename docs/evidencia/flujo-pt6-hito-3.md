# Hito 3 — Validación de respuestas con PT6

El 31 de diciembre de 2026 se ejecutó el [E2E](../../apps/api/e2e/integracion/flujo_test.go)
contra el binario local de Formularios (base `7d2b146`), PT6 en desarrollo y dos
bases PostgreSQL 17.11 independientes. Se aplicaron las migraciones de cada
servicio. El comando de sembrado también confirmó `estado=publicada` en una
ejecución separada. El E2E crea sus propios datos.

## Cómo repetir la prueba

Usa un entorno de prueba desechable. Configura el JWKS de Formularios para la
misma instancia de PT6 que emite los tokens. Ajusta los puertos según el entorno.

```sh
cd apps/api
INTEGRACION_API_URL=http://127.0.0.1:5141 \
INTEGRACION_PT6_URL=http://127.0.0.1:5161 \
go test -tags=integracion -count=1 -v ./e2e/integracion -run '^TestFlujoRespuestasPT6$'
```

PT6 emite dos tokens separados para administración y operación. El operador
intenta enviar un borrador sin completar «comentario», corrige el dato y envía
la respuesta. Tras el rechazo de una edición posterior, el E2E relee la respuesta
y comprueba la versión, el estado y el contenido. El [golden](../../apps/api/e2e/testdata/integracion/flujo.golden.md)
registra solo los pasos y códigos HTTP.

## Fallo deliberado y recuperación

En una compilación aislada con `go build -overlay` se sustituyó
`ValidacionCompleta` por `ValidacionParcial` en la llamada a `ValidarDatos`
del envío en `internal/service/respuestas.go`. El cambio solo se aplicó al
binario temporal. Así se permitió enviar una respuesta sin el campo obligatorio.
La ejecución con esa protección desactivada produjo el siguiente resultado.

```text
request_id=ec9d4c97-d01a-4cd3-abd8-2fc1d6099c3e
expected: 422
actual  : 200
Messages: Rechazar envío incompleto
--- FAIL: TestFlujoRespuestasPT6 (0.03s)
```

Al recompilar sin el overlay, el mismo escenario pasó sin cambiar el golden.

```text
request_id=737104ab-e31e-483f-9852-f392d0d1277f
--- PASS: TestFlujoRespuestasPT6 (0.03s)
```

El cliente de prueba envió ese identificador en las dos llamadas a PT6 y las
nueve a Formularios. Se verificaron ambos recuentos en los logs. Queda pendiente
demostrar la propagación entre servicios en el flujo con el consumidor acordado.
La prueba de caída de proveedor y su evidencia en rojo son un escenario separado.

## Imágenes de PT6 utilizadas

- `ghcr.io/pingeso-civil/usuarios-roles-api@sha256:579c937f90854de09d955eb95f90cbfba8950f65cccf660ebfd39218cf9ec694`
- `ghcr.io/pingeso-civil/usuarios-roles-migrate@sha256:fb1239d96d27a15bda4c9ccb13ade0a356d52e68ee0afe1373102842373fde61`
