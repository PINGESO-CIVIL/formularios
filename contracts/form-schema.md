# Formato del esquema de formulario

> **Estado:** Hito 2. El servidor meta-valida cada esquema con JSON Schema 2020-12 al
> crear, editar y publicar una versión, y valida los `datos` de las respuestas contra él
> (issue #10, `ADR-0006`). Ver [Validación en el servidor](#validación-en-el-servidor).

Cada versión de un formulario se describe con dos documentos JSON:

| Documento    | Estándar                | Responsabilidad                                                     |
| ------------ | ----------------------- | ------------------------------------------------------------------- |
| `esquema`    | JSON Schema 2020-12     | Qué datos se piden y cómo se validan. Manda la validación del servidor |
| `esquema_ui` | Propio (este documento) | Cómo se muestran: orden, secciones, widgets, textos y visibilidad   |

El motor no conoce el negocio de ningún producto: un contrato, un checklist o una
encuesta son solo combinaciones de estos dos documentos.

## `esquema`

- La raíz es siempre `"type": "object"` y los campos van en `properties`.
- Los nombres de campo van en `snake_case` y son la clave de `datos` en la respuesta.
- Se recomienda declarar `"$schema": "https://json-schema.org/draft/2020-12/schema"`.
- No se admiten `$ref` remotos: un esquema no puede cargar nada de afuera.
- `title` y `description` de cada campo sirven de etiqueta y ayuda por defecto.

### Tipos de campo base y su widget por defecto

| Campo              | JSON Schema                                        | Widget por defecto |
| ------------------ | -------------------------------------------------- | ------------------ |
| Texto corto        | `{"type": "string", "maxLength": 120}`             | `texto`            |
| Texto largo        | `{"type": "string", "maxLength": 2000}`            | `area_texto`       |
| Número entero      | `{"type": "integer", "minimum": 0}`                | `numero`           |
| Número decimal     | `{"type": "number"}`                               | `numero`           |
| Escala             | `{"type": "integer", "minimum": 1, "maximum": 5}`  | `escala` (por UI)  |
| Sí / no            | `{"type": "boolean"}`                              | `casilla`          |
| Aceptación         | `{"type": "boolean", "const": true}`               | `casilla`          |
| Fecha              | `{"type": "string", "format": "date"}`             | `fecha`            |
| Correo             | `{"type": "string", "format": "email"}`            | `texto`            |
| Selección única    | `{"type": "string", "enum": ["a", "b"]}`           | `seleccion`        |
| Selección múltiple | `{"type": "array", "items": {"enum": ["a", "b"]}, "uniqueItems": true}` | `multiple` |

Los campos obligatorios se listan en `required` en la raíz.

### Formatos propios

| Formato | Descripción                                       |
| ------- | ------------------------------------------------- |
| `rut`   | RUT chileno con dígito verificador (`12345678-5`) |

### Validación en el servidor

**Esquema** (al crear, editar y publicar una versión; errores 422 con punteros desde
`/esquema`):

- Debe ser un JSON Schema 2020-12 válido. Si trae `$schema`, debe ser
  `https://json-schema.org/draft/2020-12/schema`.
- Raíz `"type": "object"`, hasta 200 campos en la raíz, hasta 16 niveles de anidación y
  hasta 5.000 elementos en total (además del límite de 256 KiB del cuerpo).
- `$ref` solo hacia el mismo esquema (por ejemplo `#/$defs/direccion`): el servidor nunca
  descarga ni lee esquemas externos (`https://`, `file://`).

**Esquema UI (`esquema_ui`)** (al crear, editar y publicar una versión; errores 422 con
punteros desde `/esquema_ui`):

- Todas las claves son opcionales (`{}` es válido).
- Límites estructurales propios: hasta 8 niveles de anidación y hasta 2.000 elementos en
  total (además del límite de 256 KiB del cuerpo).
- Valida la estructura de las claves definidas por el contrato (`orden`, `secciones` con
  `titulo`/`campos`/`descripcion` opcional, y `campos.<c>` con `widget`, `etiqueta`,
  `ayuda`, `marcador` y `visible_si: {campo, igual}`), manteniendo extensibilidad para
  claves adicionales del frontend.
- Solo al publicar: cada campo nombrado en `orden`, `secciones`, `campos` y `visible_si`
  debe existir en `properties` de `esquema`. Un borrador puede quedar a medio editar.

**Datos de una respuesta** (errores 422 con punteros desde `/datos`, mensajes en español y
sin repetir el valor enviado):

- **Borrador (modo parcial):** se validan tipos, largos, rangos, formatos y campos no
  permitidos, pero pueden faltar los obligatorios.
- **Envío (modo completo):** además se exigen los campos de `required`.
- `format` es una **aserción**: se valida `email`, `date`, `date-time`, `time`, `uri`,
  `uuid` y los formatos propios. Un campo `required` que falta se informa en su propio
  puntero (`/datos/<campo>`), no en el objeto padre.

## `esquema_ui`

Todas las claves son opcionales; un `esquema_ui` vacío (`{}`) muestra los campos en el
orden de `properties` con su widget por defecto.

```json
{
  "orden": ["calificacion", "recomendaria", "comentario"],
  "secciones": [{ "titulo": "Evaluación", "campos": ["calificacion", "recomendaria"] }],
  "campos": {
    "calificacion": { "widget": "escala", "etiqueta": "¿Cómo evalúa la atención?" },
    "comentario": { "widget": "area_texto", "marcador": "Cuéntenos más (opcional)" },
    "correo_contacto": {
      "widget": "texto",
      "ayuda": "Solo si quiere que lo contactemos.",
      "visible_si": { "campo": "recomendaria", "igual": false }
    }
  }
}
```

| Clave                   | Tipo                         | Significado                                                                 |
| ----------------------- | ---------------------------- | --------------------------------------------------------------------------- |
| `orden`                 | lista de nombres             | Orden de los campos cuando no hay `secciones`                               |
| `secciones`             | lista de `{titulo, campos}`  | Agrupa campos; si existe, reemplaza a `orden`                               |
| `campos.<c>.widget`     | texto                        | Widget registrado en el frontend; si no existe se usa el de por defecto     |
| `campos.<c>.etiqueta`   | texto                        | Reemplaza a `title`                                                         |
| `campos.<c>.ayuda`      | texto                        | Texto de ayuda bajo el campo (`aria-describedby`)                           |
| `campos.<c>.marcador`   | texto                        | Texto de ejemplo dentro del campo vacío                                     |
| `campos.<c>.visible_si` | `{campo, igual}`             | Muestra el campo solo si otro campo tiene ese valor                         |

Widgets base: `texto`, `area_texto`, `numero`, `escala`, `fecha`, `casilla`,
`interruptor`, `seleccion`, `radio` y `multiple`. Cada producto puede registrar widgets
propios en el frontend con otro nombre, sin cambiar el servidor.

> Ocultar un campo con `visible_si` es solo visual. El servidor valida siempre con
> `esquema`: si un campo oculto es obligatorio, el envío falla. Para campos condicionales
> se usa `if`/`then` de JSON Schema.

## Ciclo de vida de una versión

1. `POST /api/formularios/{id}/versiones` crea el borrador con el **siguiente número**
   (1, 2, 3…). Sin cuerpo copia la última versión. Solo puede haber un borrador por
   formulario (RN-FOR-02).
2. `PUT /api/formularios/{id}/versiones/{version_id}` reemplaza `esquema`, `esquema_ui`
   y `notas` mientras sea borrador.
3. `POST …/publicar` valida el esquema y deja la versión **publicada e inmutable**
   (RN-FOR-01). Las respuestas siempre se guardan contra una versión publicada.

## Ejemplos

Los datos simulados del Hito 1 (`apps/api/internal/store/memoria/formularios.go`) traen
una encuesta, un checklist con secciones, un consentimiento y un formulario archivado,
sin nombres de productos reales.
