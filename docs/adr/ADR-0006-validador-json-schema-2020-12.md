# ADR-0006: Adopción de `santhosh-tekuri/jsonschema/v6` para validación JSON Schema 2020-12

- Estado: propuesto (issue #10, Hito 2)
- Fecha: 2026-12-01
- Relacionado con: ADR-0004, `contracts/form-schema.md`, `RN-FOR-06`, `RN-FOR-08`, `MF-25`, `MF-28`

## Contexto

El motor de formularios (PT4) define la estructura de cada versión mediante **JSON Schema
Draft 2020-12** (`contracts/form-schema.md`) y exige dos validaciones en el servidor:

1. **Al crear, editar o publicar una versión (`RN-FOR-08`, `MF-28`):** meta-validar que
   `esquema` sea un documento JSON Schema 2020-12 válido, sin referencias externas (`$ref`
   remoto ni carga de archivos locales) y dentro de límites explícitos de tamaño,
   profundidad y nodos.
2. **Al guardar borradores y enviar respuestas (`RN-FOR-06`, `MF-25`):** validar `datos`
   contra el esquema compilado de la versión en modo parcial (tipos y restricciones de
   los campos enviados, sin exigir obligatorios) y en modo completo (incluyendo
   `required`, condicionales `if`/`then`/`else`, `$defs`/`$ref` internos y formatos
   propios como `rut` con dígito verificador), devolviendo errores por campo en español
   con punteros JSON (RFC 6901).

La tabla del stack del DAS §3 no incluye una librería de validación JSON Schema porque es
una necesidad propia del dominio de `formularios`.

## Decisión

Incorporar `github.com/santhosh-tekuri/jsonschema/v6` en versión exacta **`v6.0.3`** en
`apps/api/go.mod`, encapsulada exclusivamente en el paquete
`apps/api/internal/service/esquema`.

Configuración obligatoria del compilador dentro de `internal/service/esquema`:

- Borrador por defecto y único admitido: **Draft 2020-12** (`jsonschema.Draft2020`).
- Validación de formatos activada explícitamente (`Compiler.AssertFormat()`).
- Cargador de URLs cerrado (`UseLoader` que rechaza cualquier carga remota o de disco),
  además de una inspección previa del árbol que prohíbe `$ref`/`$dynamicRef` no locales y
  aplica límites de tamaño (`256 KiB`), profundidad (`16`), propiedades en la raíz (`200`)
  y cantidad de nodos (`5000`).
- Registro único y centralizado de formatos propios (`formatos.go`, partiendo por `rut`).
- Traducción de errores del árbol `ValidationError` y sus `kind.*` a mensajes en español
  con punteros RFC 6901 (`/esquema/...` y `/datos/...`).

## Alternativas consideradas

1. **Implementación propia en Go:** descartada por alto riesgo de divergencia respecto al
   estándar Draft 2020-12 (`$defs`, `$ref`, `if`/`then`/`else`, `allOf`/`anyOf`/`oneOf`,
   `dependentRequired`, `uniqueItems`, formatos RFC y meta-esquema completo) y costo de
   mantenimiento.
2. **`xeipuuv/gojsonschema`:** descartada porque no soporta Draft 2020-12 y su desarrollo
   está estancado.
3. **`qri-io/jsonschema`:** descartada por menor cobertura de la suite oficial Draft
   2020-12 y menos herramientas estructuradas para traducir errores por palabra clave.

## Consecuencias

- Cobertura completa de la especificación JSON Schema Draft 2020-12 y su meta-esquema
  embebido (sin llamadas de red).
- No introduce dependencias transitivas nuevas: solo utiliza `golang.org/x/text`, ya
  presente en `apps/api/go.mod`.
- Queda aislada tras `internal/service/esquema`, de modo que `internal/api` e
  `internal/store` no importan la librería y `TestLimitesDeCapas` se mantiene intacto.
- Queda cubierta automáticamente por `govulncheck` y `trivy` en el job `seguridad` de CI.
