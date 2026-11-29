import type { VersionFormularioContrato } from "@/api/cliente"

export const VERSION_ENCUESTA_ID = "20000000-0000-4000-8000-000000000001"
export const VERSION_CHECKLIST_ID = "20000000-0000-4000-8000-000000000002"
export const VERSION_CONSENTIMIENTO_ID = "20000000-0000-4000-8000-000000000003"

/**
 * Versiones simuladas genéricas para el Hito 1 (encuesta, checklist y consentimiento),
 * sin nombres de productos reales (DAS §2 y AGENTS.md).
 */
export const VERSIONES_SIMULADAS: Record<string, VersionFormularioContrato> = {
  [VERSION_ENCUESTA_ID]: {
    id: VERSION_ENCUESTA_ID,
    formulario_id: "10000000-0000-4000-8000-000000000001",
    numero: 1,
    estado: "publicada",
    nombre_formulario: "Encuesta de satisfacción",
    descripcion_formulario:
      "Recolección genérica de evaluación de atención con los cinco tipos de campo básicos.",
    publicada_en: "2026-11-20T14:00:00Z",
    esquema: {
      type: "object",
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
          maxLength: 400,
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
      placeholders: {
        calificacion: "Ej. 5",
        comentario: "Cuéntanos qué podemos mejorar...",
      },
    },
  },
  [VERSION_CHECKLIST_ID]: {
    id: VERSION_CHECKLIST_ID,
    formulario_id: "10000000-0000-4000-8000-000000000002",
    numero: 2,
    estado: "publicada",
    nombre_formulario: "Checklist de inspección",
    descripcion_formulario:
      "Lista de verificación genérica para revisión periódica de equipamiento.",
    publicada_en: "2026-11-21T09:00:00Z",
    esquema: {
      type: "object",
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
          maxLength: 500,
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
      placeholders: {
        codigo_equipo: "Ej. EQ-104",
        horas_uso: "Ej. 120.5",
        observaciones: "Registra cualquier hallazgo relevante...",
      },
    },
  },
  [VERSION_CONSENTIMIENTO_ID]: {
    id: VERSION_CONSENTIMIENTO_ID,
    formulario_id: "10000000-0000-4000-8000-000000000003",
    numero: 1,
    estado: "publicada",
    nombre_formulario: "Consentimiento informado",
    descripcion_formulario:
      "Registro genérico de aceptación de términos y preferencias de contacto.",
    publicada_en: "2026-11-22T12:00:00Z",
    esquema: {
      type: "object",
      required: ["nombre_completo", "fecha_aceptacion", "modalidad", "acepta_terminos"],
      properties: {
        nombre_completo: {
          type: "string",
          title: "Nombre completo",
          minLength: 3,
          maxLength: 120,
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
        edad: {
          type: "integer",
          title: "Edad",
          minimum: 18,
          maximum: 120,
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
      placeholders: {
        nombre_completo: "Ej. Ana Pérez Soto",
        edad: "Ej. 30",
      },
    },
  },
}

export const LISTA_VERSIONES_DEMO = Object.values(VERSIONES_SIMULADAS)
