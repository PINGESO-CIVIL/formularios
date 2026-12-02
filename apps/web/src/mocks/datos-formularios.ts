import type { FormularioContrato, VersionFormularioContrato } from "@/api/cliente"

const ACTOR_SIMULADO = "99999999-9999-4999-8999-999999999999"

export const FORMULARIO_ENCUESTA_ID = "10000000-0000-4000-8000-000000000001"
export const VERSION_ENCUESTA_ID = "20000000-0000-4000-8000-000000000001"
export const VERSION_BORRADOR_ENCUESTA_ID = "20000000-0000-4000-8000-000000000004"

export const FORMULARIO_CHECKLIST_ID = "10000000-0000-4000-8000-000000000002"
export const VERSION_CHECKLIST_ID = "20000000-0000-4000-8000-000000000002"

export const FORMULARIO_CONSENTIMIENTO_ID = "10000000-0000-4000-8000-000000000003"
export const VERSION_CONSENTIMIENTO_ID = "20000000-0000-4000-8000-000000000003"

/**
 * Formularios simulados genéricos alineados con `FormularioDTO` del contrato generado
 * (`contracts/openapi.yaml`) y los UUIDs de `apps/api/internal/store/memoria/formularios.go`,
 * sin nombres de productos reales.
 */
export const FORMULARIOS_SIMULADOS: Record<string, FormularioContrato> = {
  [FORMULARIO_ENCUESTA_ID]: {
    id: FORMULARIO_ENCUESTA_ID,
    nombre: "Encuesta de satisfacción",
    descripcion:
      "Recolección genérica de evaluación de atención con los cinco tipos de campo básicos.",
    categoria: "encuesta",
    etiquetas: ["satisfaccion", "atencion"],
    estado: "activo",
    respuesta_unica: false,
    creado_por: ACTOR_SIMULADO,
    creado_en: "2026-11-18T09:00:00Z",
    actualizado_en: "2026-11-18T09:00:00Z",
    version_vigente: {
      id: VERSION_ENCUESTA_ID,
      numero: 1,
      publicada_en: "2026-11-18T10:30:00Z",
    },
  },
  [FORMULARIO_CHECKLIST_ID]: {
    id: FORMULARIO_CHECKLIST_ID,
    nombre: "Checklist de inspección",
    descripcion:
      "Lista de verificación genérica para revisión periódica de equipamiento.",
    categoria: "checklist",
    etiquetas: ["mantencion"],
    estado: "activo",
    respuesta_unica: false,
    creado_por: ACTOR_SIMULADO,
    creado_en: "2026-11-19T09:00:00Z",
    actualizado_en: "2026-11-19T09:00:00Z",
    version_vigente: {
      id: VERSION_CHECKLIST_ID,
      numero: 1,
      publicada_en: "2026-11-19T10:30:00Z",
    },
  },
  [FORMULARIO_CONSENTIMIENTO_ID]: {
    id: FORMULARIO_CONSENTIMIENTO_ID,
    nombre: "Consentimiento informado",
    descripcion:
      "Registro genérico de aceptación de términos y preferencias de contacto.",
    categoria: "consentimiento",
    etiquetas: ["legal"],
    estado: "activo",
    respuesta_unica: false,
    creado_por: ACTOR_SIMULADO,
    creado_en: "2026-11-19T09:00:00Z",
    actualizado_en: "2026-11-19T09:00:00Z",
    version_vigente: {
      id: VERSION_CONSENTIMIENTO_ID,
      numero: 1,
      publicada_en: "2026-11-19T10:30:00Z",
    },
  },
}

/**
 * Versiones publicadas simuladas alineadas con `VersionDTO` y `contracts/form-schema.md`.
 */
export const VERSIONES_SIMULADAS: Record<string, VersionFormularioContrato> = {
  [VERSION_ENCUESTA_ID]: {
    id: VERSION_ENCUESTA_ID,
    formulario_id: FORMULARIO_ENCUESTA_ID,
    numero: 1,
    estado: "publicada",
    notas: "Versión inicial.",
    creado_por: ACTOR_SIMULADO,
    creado_en: "2026-11-18T10:00:00Z",
    publicada_por: ACTOR_SIMULADO,
    publicada_en: "2026-11-18T10:30:00Z",
    esquema: {
      $schema: "https://json-schema.org/draft/2020-12/schema",
      type: "object",
      title: "Encuesta de satisfacción",
      required: ["calificacion", "canal_atencion", "fecha_atencion"],
      properties: {
        calificacion: {
          type: "integer",
          title: "Calificación general",
          description: "Ingresa una nota entre 1 y 5.",
          minimum: 1,
          maximum: 5,
        },
        canal_atencion: {
          type: "string",
          title: "Canal de atención",
          enum: ["presencial", "telefonico", "en_linea"],
        },
        fecha_atencion: {
          type: "string",
          format: "date",
          title: "Fecha de atención",
        },
        recomendaria: {
          type: "boolean",
          title: "Recomendaría este servicio",
          default: true,
        },
        comentario: {
          type: "string",
          title: "Comentario adicional",
          maxLength: 500,
        },
      },
    },
    esquema_ui: {
      secciones: [
        {
          titulo: "Evaluación",
          descripcion: "Indica tu experiencia general con el servicio recibido.",
          campos: ["calificacion", "canal_atencion", "fecha_atencion"],
        },
        {
          titulo: "Comentarios",
          campos: ["recomendaria", "comentario"],
        },
      ],
      campos: {
        calificacion: {
          widget: "escala",
          etiqueta: "¿Cómo evalúa la atención?",
          marcador: "Ej. 5",
        },
        canal_atencion: {
          widget: "seleccion",
        },
        fecha_atencion: {
          widget: "fecha",
        },
        recomendaria: {
          widget: "interruptor",
        },
        comentario: {
          widget: "area_texto",
          marcador: "Cuéntanos qué podemos mejorar...",
        },
      },
    },
  },
  [VERSION_CHECKLIST_ID]: {
    id: VERSION_CHECKLIST_ID,
    formulario_id: FORMULARIO_CHECKLIST_ID,
    numero: 1,
    estado: "publicada",
    notas: "Versión inicial.",
    creado_por: ACTOR_SIMULADO,
    creado_en: "2026-11-19T10:00:00Z",
    publicada_por: ACTOR_SIMULADO,
    publicada_en: "2026-11-19T10:30:00Z",
    esquema: {
      $schema: "https://json-schema.org/draft/2020-12/schema",
      type: "object",
      title: "Checklist de inspección",
      required: ["codigo_equipo", "fecha_inspeccion", "estado_general"],
      properties: {
        codigo_equipo: {
          type: "string",
          title: "Código de equipo",
          minLength: 2,
          maxLength: 40,
        },
        fecha_inspeccion: {
          type: "string",
          format: "date",
          title: "Fecha de inspección",
        },
        estado_general: {
          type: "string",
          title: "Estado general",
          enum: ["optimo", "con_observaciones", "requiere_mantencion"],
        },
        horas_uso: {
          type: "number",
          title: "Horas de uso registradas",
          minimum: 0,
        },
        verificacion_visual: {
          type: "boolean",
          title: "Verificación visual aprobada",
        },
        limpieza_completa: {
          type: "boolean",
          title: "Limpieza completa realizada",
        },
        observaciones: {
          type: "string",
          title: "Observaciones técnicas",
          maxLength: 1000,
        },
      },
    },
    esquema_ui: {
      orden: [
        "codigo_equipo",
        "fecha_inspeccion",
        "estado_general",
        "horas_uso",
        "verificacion_visual",
        "limpieza_completa",
        "observaciones",
      ],
      campos: {
        codigo_equipo: {
          widget: "texto",
          marcador: "Ej. EQ-104",
        },
        horas_uso: {
          widget: "numero",
          marcador: "Ej. 120.5",
        },
        verificacion_visual: {
          widget: "casilla",
        },
        limpieza_completa: {
          widget: "casilla",
        },
        observaciones: {
          widget: "area_texto",
          marcador: "Registra cualquier hallazgo relevante...",
        },
      },
    },
  },
  [VERSION_CONSENTIMIENTO_ID]: {
    id: VERSION_CONSENTIMIENTO_ID,
    formulario_id: FORMULARIO_CONSENTIMIENTO_ID,
    numero: 1,
    estado: "publicada",
    notas: "Versión inicial.",
    creado_por: ACTOR_SIMULADO,
    creado_en: "2026-11-19T10:00:00Z",
    publicada_por: ACTOR_SIMULADO,
    publicada_en: "2026-11-19T10:30:00Z",
    esquema: {
      $schema: "https://json-schema.org/draft/2020-12/schema",
      type: "object",
      title: "Consentimiento informado",
      required: ["nombre_completo", "fecha_aceptacion", "modalidad", "acepta_terminos"],
      properties: {
        nombre_completo: {
          type: "string",
          title: "Nombre completo",
          minLength: 3,
          maxLength: 120,
        },
        edad: {
          type: "integer",
          title: "Edad",
          minimum: 18,
          maximum: 120,
        },
        fecha_aceptacion: {
          type: "string",
          format: "date",
          title: "Fecha de aceptación",
        },
        modalidad: {
          type: "string",
          title: "Modalidad de firma",
          enum: ["presencial", "remota"],
        },
        acepta_terminos: {
          type: "boolean",
          title: "Declaro haber leído y aceptado los términos informados",
        },
        autoriza_contacto: {
          type: "boolean",
          title: "Autorizo recibir avisos de seguimiento",
        },
      },
    },
    esquema_ui: {
      secciones: [
        {
          titulo: "Antecedentes",
          campos: ["nombre_completo", "edad", "fecha_aceptacion", "modalidad"],
        },
        {
          titulo: "Declaración",
          campos: ["acepta_terminos", "autoriza_contacto"],
        },
      ],
      campos: {
        nombre_completo: {
          widget: "texto",
          marcador: "Ej. Ana Pérez Soto",
        },
        edad: {
          widget: "numero",
          marcador: "Ej. 30",
        },
        fecha_aceptacion: {
          widget: "fecha",
        },
        modalidad: {
          widget: "seleccion",
        },
        acepta_terminos: {
          widget: "casilla",
        },
        autoriza_contacto: {
          widget: "casilla",
        },
      },
    },
  },
  [VERSION_BORRADOR_ENCUESTA_ID]: {
    id: VERSION_BORRADOR_ENCUESTA_ID,
    formulario_id: FORMULARIO_ENCUESTA_ID,
    numero: 2,
    estado: "borrador",
    notas: "Borrador editable de demostración.",
    creado_por: ACTOR_SIMULADO,
    creado_en: "2026-11-24T15:00:00Z",
    esquema: {
      $schema: "https://json-schema.org/draft/2020-12/schema",
      type: "object",
      title: "Encuesta de satisfacción (borrador v2)",
      required: ["calificacion", "canal_atencion"],
      properties: {
        calificacion: {
          type: "integer",
          title: "Calificación general",
          minimum: 1,
          maximum: 5,
        },
        canal_atencion: {
          type: "string",
          title: "Canal de atención",
          enum: ["presencial", "telefonico", "en_linea"],
        },
        comentario: {
          type: "string",
          title: "Comentario adicional",
          maxLength: 500,
        },
      },
    },
    esquema_ui: {
      orden: ["calificacion", "canal_atencion", "comentario"],
      campos: {
        calificacion: { widget: "escala", etiqueta: "¿Cómo evalúa la atención?" },
        canal_atencion: { widget: "seleccion" },
        comentario: { widget: "area_texto" },
      },
    },
  },
}

export interface OpcionFormularioDemo {
  formulario: FormularioContrato
  version: VersionFormularioContrato
}

export const LISTA_FORMULARIOS_DEMO: OpcionFormularioDemo[] = Object.values(
  FORMULARIOS_SIMULADOS,
).map((formulario) => ({
  formulario,
  version: VERSIONES_SIMULADAS[formulario.version_vigente?.id ?? ""],
}))
