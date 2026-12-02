# ADR-0006: Validación con JSON Schema 2020-12 usando santhosh-tekuri/jsonschema

- Estado: aceptado
- Fecha: 2026-11-30

## Contexto

El esquema de cada versión de formulario es un JSON Schema 2020-12 (`contracts/form-schema.md`).
El servidor tiene que:

- Rechazar al crear, editar y publicar un `esquema` o `esquema_ui` que no cumpla el
  estándar, que pida cargar documentos externos o que sea patológico (RN-FOR-08, MF-28).
  _(Nota de trazabilidad: el texto inicial del issue #10 referenciaba esta regla como
  `RN-FOR-07`, pero en el catálogo consolidado [`docs/requerimientos.md`](../requerimientos.md)
  corresponde a `RN-FOR-08`; `RN-FOR-07` designa el envío único y atómico de respuestas.)_
- Validar los `datos` de una respuesta contra la versión publicada, con errores por campo
  en español: en modo parcial para borradores y completo para el envío (RN-FOR-06, MF-25).
- Validar formatos propios del dominio, como el RUT con dígito verificador.

La biblioteca estándar de Go no implementa JSON Schema, y la tabla de versiones del DAS §3
no incluye una. El issue #10 pide justificar en un ADR la biblioteca que se agregue.

## Decisión

Usar **`github.com/santhosh-tekuri/jsonschema/v6` v6.0.3**, fijada en `apps/api/go.mod`:

- Implementa 2020-12 completo, con los meta-esquemas incluidos: **meta-valida sin red**.
- Permite reemplazar el cargador de URLs: usamos uno que **rechaza toda referencia
  externa** (`https://`, `file://`). Sin él, la biblioteca leería archivos locales con
  `file://`, así que la prueba `TestCompilarEsquemaNoLeeArchivosLocales` lo verifica.
- Expone errores estructurados (tipo de regla y puntero de la instancia): con ellos armamos
  mensajes en español por campo, sin repetir el valor enviado.
- Permite registrar formatos propios (`rut`) y hacer que `format` sea una aserción.
- Usa el motor `regexp` de Go (RE2, tiempo lineal), así que un `pattern` no puede
  provocar ReDoS.
- En el binario solo agrega `golang.org/x/text` (`go list -deps ./cmd/api`), y
  `govulncheck` no informa vulnerabilidades. `github.com/dlclark/regexp2` aparece en
  `go.sum` por el grafo de módulos (motor de regex ECMA opcional), pero no se usa ni se
  compila.

El validador vive en `internal/service` (`esquema.go`, `esquema_ui.go` y `formatos.go`),
sin HTTP ni SQL. Límites propios: hasta 16 niveles de anidación y 5.000 elementos por
`esquema` (y hasta 8 niveles y 2.000 elementos para `esquema_ui`, validando además
`orden`, `secciones` y `campos` según `contracts/form-schema.md`), además de los 256 KiB
del cuerpo HTTP y los 200 campos en la raíz.

## Consecuencias

- Una dependencia más en `go.mod`, que vigilan Trivy y govulncheck. Subirla de versión es
  un PR propio (DAS §3).
- Los mensajes de error son nuestros: un tipo de regla nuevo sin traducción usa un mensaje
  genérico en español hasta que se agregue.
- Respuestas (issue #11) solo tiene que llamar a `service.ValidarDatos` (o compilar una
  vez con `CompilarEsquema` y llamar a `Validar`) con el modo que corresponda.
