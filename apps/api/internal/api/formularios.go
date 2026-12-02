package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
)

// maxBytesVersion limita el cuerpo de las operaciones que reciben un esquema (RN-FOR-08).
const maxBytesVersion = 256 * 1024

const (
	tagFormularios = "Formularios"
	tagVersiones   = "Versiones"
)

// FormularioDTO representa un formulario en el contrato HTTP.
type FormularioDTO struct {
	ID             string             `json:"id" format:"uuid" example:"10000000-0000-4000-8000-000000000001" doc:"Identificador del formulario"`
	Codigo         string             `json:"codigo,omitempty" example:"encuesta-satisfaccion" doc:"Identificador estable elegido por el producto; se omite si no tiene"`
	Nombre         string             `json:"nombre" example:"Encuesta de satisfacción" doc:"Nombre visible del formulario"`
	Descripcion    string             `json:"descripcion" example:"Evaluación breve de una atención recibida." doc:"Descripción para quien lo administra"`
	Categoria      string             `json:"categoria" example:"encuesta" doc:"Categoría libre para agrupar formularios"`
	Etiquetas      []string           `json:"etiquetas" example:"[\"satisfaccion\",\"atencion\"]" doc:"Etiquetas libres para buscar y agrupar"`
	Estado         string             `json:"estado" enum:"activo,archivado" example:"activo" doc:"Un formulario archivado no admite versiones nuevas ni respuestas"`
	RespuestaUnica bool               `json:"respuesta_unica" example:"false" doc:"Si es true, cada usuario tiene como máximo una respuesta por sujeto; si es false, puede enviar varias"`
	CreadoPor      string             `json:"creado_por" format:"uuid" example:"99999999-9999-4999-8999-999999999999" doc:"Claim sub de quien lo creó"`
	CreadoEn       time.Time          `json:"creado_en" example:"2026-11-18T09:00:00Z" doc:"Fecha de creación (RFC 3339)"`
	ActualizadoEn  time.Time          `json:"actualizado_en" example:"2026-11-18T09:00:00Z" doc:"Fecha de la última modificación (RFC 3339)"`
	VersionVigente *VersionVigenteDTO `json:"version_vigente,omitempty" doc:"Última versión publicada; se omite si aún no hay ninguna"`
}

// VersionVigenteDTO identifica la versión publicada con la que se responde el formulario.
type VersionVigenteDTO struct {
	ID          string    `json:"id" format:"uuid" example:"20000000-0000-4000-8000-000000000001" doc:"Identificador de la versión"`
	Numero      int       `json:"numero" minimum:"1" example:"1" doc:"Número correlativo de la versión"`
	PublicadaEn time.Time `json:"publicada_en" example:"2026-11-18T10:30:00Z" doc:"Fecha de publicación (RFC 3339)"`
}

// VersionDTO representa una versión de formulario en el contrato HTTP.
type VersionDTO struct {
	ID           string         `json:"id" format:"uuid" example:"20000000-0000-4000-8000-000000000001" doc:"Identificador de la versión"`
	FormularioID string         `json:"formulario_id" format:"uuid" example:"10000000-0000-4000-8000-000000000001" doc:"Formulario al que pertenece"`
	Numero       int            `json:"numero" minimum:"1" example:"1" doc:"Número correlativo y único dentro del formulario"`
	Estado       string         `json:"estado" enum:"borrador,publicada" example:"publicada" doc:"Una versión publicada es inmutable"`
	Esquema      map[string]any `json:"esquema" doc:"Estructura y validación de los datos en JSON Schema 2020-12 (ver contracts/form-schema.md)"`
	EsquemaUI    map[string]any `json:"esquema_ui" doc:"Presentación: orden, secciones, widgets y visibilidad (ver contracts/form-schema.md)"`
	Notas        string         `json:"notas" example:"Versión inicial." doc:"Notas internas de la versión"`
	CreadoPor    string         `json:"creado_por" format:"uuid" example:"99999999-9999-4999-8999-999999999999" doc:"Claim sub de quien creó el borrador"`
	CreadoEn     time.Time      `json:"creado_en" example:"2026-11-18T10:00:00Z" doc:"Fecha de creación (RFC 3339)"`
	PublicadaPor string         `json:"publicada_por,omitempty" format:"uuid" example:"99999999-9999-4999-8999-999999999999" doc:"Claim sub de quien publicó; solo en versiones publicadas"`
	PublicadaEn  *time.Time     `json:"publicada_en,omitempty" example:"2026-11-18T10:30:00Z" doc:"Fecha de publicación; solo en versiones publicadas"`
}

// CrearFormularioInput define la entrada de POST /api/formularios (RF-FOR-01).
type CrearFormularioInput struct {
	Body struct {
		Codigo         string   `json:"codigo,omitempty" maxLength:"80" pattern:"^[a-z0-9]+(-[a-z0-9]+)*$" example:"encuesta-satisfaccion" doc:"Identificador estable y único elegido por el producto, en minúsculas y guiones. No cambia después de creado"`
		Nombre         string   `json:"nombre" minLength:"1" maxLength:"120" example:"Encuesta de satisfacción" doc:"Nombre visible del formulario"`
		Descripcion    string   `json:"descripcion,omitempty" maxLength:"1000" example:"Evaluación breve de una atención recibida." doc:"Descripción opcional"`
		Categoria      string   `json:"categoria,omitempty" maxLength:"60" example:"encuesta" doc:"Categoría opcional"`
		Etiquetas      []string `json:"etiquetas,omitempty" maxItems:"20" example:"[\"satisfaccion\"]" doc:"Hasta 20 etiquetas de 40 caracteres como máximo"`
		RespuestaUnica bool     `json:"respuesta_unica,omitempty" doc:"Si es true, cada usuario puede tener una sola respuesta por sujeto. Por defecto false: se aceptan varias"`
	}
}

// ActualizarFormularioInput define la entrada de PATCH /api/formularios/{id} (RF-FOR-03).
// Solo se modifican los campos presentes.
type ActualizarFormularioInput struct {
	ID   string `path:"id" format:"uuid" doc:"Identificador del formulario"`
	Body struct {
		Nombre      *string   `json:"nombre,omitempty" minLength:"1" maxLength:"120" example:"Encuesta de satisfacción 2026" doc:"Nuevo nombre"`
		Descripcion *string   `json:"descripcion,omitempty" maxLength:"1000" doc:"Nueva descripción"`
		Categoria   *string   `json:"categoria,omitempty" maxLength:"60" doc:"Nueva categoría"`
		Etiquetas   *[]string `json:"etiquetas,omitempty" maxItems:"20" doc:"Reemplaza todas las etiquetas"`
		// RespuestaUnica no tiene efecto sobre las respuestas ya iniciadas.
		RespuestaUnica *bool `json:"respuesta_unica,omitempty" doc:"Cambia la regla de una o varias respuestas por sujeto para las respuestas que se inicien desde ahora"`
	}
}

// ListarFormulariosInput define filtros y paginación de GET /api/formularios (RF-FOR-02).
type ListarFormulariosInput struct {
	Estado         string `query:"estado" enum:"activo,archivado" doc:"Filtra por estado"`
	Categoria      string `query:"categoria" maxLength:"60" doc:"Filtra por categoría exacta"`
	Codigo         string `query:"codigo" maxLength:"80" pattern:"^[a-z0-9]+(-[a-z0-9]+)*$" doc:"Filtra por código exacto"`
	Busqueda       string `query:"busqueda" maxLength:"120" doc:"Busca en el nombre, sin distinguir mayúsculas"`
	Limite         int    `query:"limite" minimum:"1" maximum:"100" default:"20" doc:"Cantidad máxima de resultados por página"`
	Desplazamiento int    `query:"desplazamiento" minimum:"0" maximum:"10000" default:"0" doc:"Cantidad de registros a omitir"`
}

// FormularioIDInput identifica un formulario por la ruta.
type FormularioIDInput struct {
	ID string `path:"id" format:"uuid" example:"10000000-0000-4000-8000-000000000001" doc:"Identificador del formulario"`
}

// CuerpoCrearVersion es el cuerpo opcional de POST /api/formularios/{id}/versiones.
type CuerpoCrearVersion struct {
	Esquema   map[string]any `json:"esquema,omitempty" doc:"Esquema inicial; si se omite se copia el de la última versión"`
	EsquemaUI map[string]any `json:"esquema_ui,omitempty" doc:"Esquema de presentación inicial"`
	Notas     *string        `json:"notas,omitempty" maxLength:"500" doc:"Notas internas"`
}

// CrearVersionInput define la entrada de POST /api/formularios/{id}/versiones (RF-FOR-04).
type CrearVersionInput struct {
	ID   string              `path:"id" format:"uuid" example:"10000000-0000-4000-8000-000000000002" doc:"Identificador del formulario"`
	Body *CuerpoCrearVersion `required:"false"`
}

// VersionIDInput identifica una versión dentro de su formulario.
type VersionIDInput struct {
	ID        string `path:"id" format:"uuid" example:"10000000-0000-4000-8000-000000000001" doc:"Identificador del formulario"`
	VersionID string `path:"version_id" format:"uuid" example:"20000000-0000-4000-8000-000000000004" doc:"Identificador de la versión"`
}

// EditarVersionInput define la entrada de PUT /api/formularios/{id}/versiones/{version_id}
// (RF-FOR-04). Reemplaza el contenido completo del borrador.
type EditarVersionInput struct {
	VersionIDInput
	Body struct {
		Esquema   map[string]any `json:"esquema" doc:"Esquema JSON Schema 2020-12 completo"`
		EsquemaUI map[string]any `json:"esquema_ui,omitempty" doc:"Esquema de presentación completo; si se omite queda vacío"`
		Notas     string         `json:"notas,omitempty" maxLength:"500" doc:"Notas internas"`
	}
}

// ListarVersionesInput define filtros y paginación de GET /api/formularios/{id}/versiones.
type ListarVersionesInput struct {
	ID             string `path:"id" format:"uuid" example:"10000000-0000-4000-8000-000000000001" doc:"Identificador del formulario"`
	Estado         string `query:"estado" enum:"borrador,publicada" doc:"Filtra por estado"`
	Limite         int    `query:"limite" minimum:"1" maximum:"100" default:"20" doc:"Cantidad máxima de resultados por página"`
	Desplazamiento int    `query:"desplazamiento" minimum:"0" maximum:"10000" default:"0" doc:"Cantidad de registros a omitir"`
}

// FormularioOutput envuelve un formulario.
type FormularioOutput struct{ Body FormularioDTO }

// VersionOutput envuelve una versión.
type VersionOutput struct{ Body VersionDTO }

// ListarFormulariosOutput envuelve un listado paginado de formularios.
type ListarFormulariosOutput struct {
	Body struct {
		Elementos      []FormularioDTO `json:"elementos" doc:"Formularios de esta página, más recientes primero"`
		Total          int             `json:"total" example:"3" doc:"Cantidad total que cumple los filtros"`
		Limite         int             `json:"limite" example:"20" doc:"Límite aplicado"`
		Desplazamiento int             `json:"desplazamiento" example:"0" doc:"Desplazamiento aplicado"`
	}
}

// ListarVersionesOutput envuelve un listado paginado de versiones.
type ListarVersionesOutput struct {
	Body struct {
		Elementos      []VersionDTO `json:"elementos" doc:"Versiones de esta página, la más nueva primero"`
		Total          int          `json:"total" example:"2" doc:"Cantidad total que cumple los filtros"`
		Limite         int          `json:"limite" example:"20" doc:"Límite aplicado"`
		Desplazamiento int          `json:"desplazamiento" example:"0" doc:"Desplazamiento aplicado"`
	}
}

// disponible responde 503 si el servicio no fue inyectado (por ejemplo, al generar el
// contrato), sin repetir el chequeo en cada handler.
func disponible[I, O any](svc service.ServicioFormularios, h func(context.Context, *I) (*O, error)) func(context.Context, *I) (*O, error) {
	return func(ctx context.Context, in *I) (*O, error) {
		if svc == nil {
			return nil, huma.Error503ServiceUnavailable("El servicio de formularios no está disponible.")
		}
		return h(ctx, in)
	}
}

// registrarFormularios registra los endpoints de formularios y versiones (RF-FOR-01 a 06).
// Solo traduce HTTP <-> service: nunca importa ni invoca internal/store.
func registrarFormularios(api huma.API, svc service.ServicioFormularios) {
	errConsulta := []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound}
	errListado := []int{http.StatusUnauthorized, http.StatusForbidden}
	errMutacion := []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusConflict}

	huma.Register(api, conPermiso(huma.Operation{
		OperationID:   "crearFormulario",
		Method:        http.MethodPost,
		Path:          "/api/formularios",
		Summary:       "Crea un formulario",
		Description:   "Crea la definición maestra de un formulario en estado activo, sin versiones (RF-FOR-01).",
		Tags:          []string{tagFormularios},
		DefaultStatus: http.StatusCreated,
		Errors:        errListado,
	}, permisoFormulariosAdministrar), disponible(svc, func(ctx context.Context, in *CrearFormularioInput) (*FormularioOutput, error) {
		identidad, _ := IdentidadDesdeContexto(ctx)
		f, err := svc.CrearFormulario(ctx, service.CrearFormularioEntrada{
			Codigo: in.Body.Codigo, Nombre: in.Body.Nombre, Descripcion: in.Body.Descripcion,
			Categoria: in.Body.Categoria, Etiquetas: in.Body.Etiquetas,
			RespuestaUnica: in.Body.RespuestaUnica,
			ActorID:        identidad.UsuarioID,
		})
		return salidaFormulario(f, err)
	}))

	huma.Register(api, conPermiso(huma.Operation{
		OperationID: "listarFormularios",
		Method:      http.MethodGet,
		Path:        "/api/formularios",
		Summary:     "Lista formularios con filtros y paginación",
		Description: "Lista formularios filtrando por estado, categoría o nombre, más recientes primero (RF-FOR-02).",
		Tags:        []string{tagFormularios},
		Errors:      errListado,
	}, permisoAutenticado), disponible(svc, func(ctx context.Context, in *ListarFormulariosInput) (*ListarFormulariosOutput, error) {
		pagina, err := svc.ListarFormularios(ctx, service.FiltroFormularios{
			Estado: service.EstadoFormulario(in.Estado), Categoria: in.Categoria, Codigo: in.Codigo,
			Busqueda: in.Busqueda,
			Limite:   in.Limite, Desplazamiento: in.Desplazamiento,
		})
		if err != nil {
			return nil, traducirErrorFormularios(err)
		}
		salida := &ListarFormulariosOutput{}
		salida.Body.Elementos = make([]FormularioDTO, 0, len(pagina.Elementos))
		for _, f := range pagina.Elementos {
			salida.Body.Elementos = append(salida.Body.Elementos, aFormularioDTO(f))
		}
		salida.Body.Total, salida.Body.Limite, salida.Body.Desplazamiento = pagina.Total, pagina.Limite, pagina.Desplazamiento
		return salida, nil
	}))

	huma.Register(api, conPermiso(huma.Operation{
		OperationID: "obtenerFormulario",
		Method:      http.MethodGet,
		Path:        "/api/formularios/{id}",
		Summary:     "Obtiene un formulario con su versión vigente",
		Description: "Devuelve el formulario y, si existe, su última versión publicada en version_vigente (RF-FOR-02).",
		Tags:        []string{tagFormularios},
		Errors:      errConsulta,
	}, permisoAutenticado), disponible(svc, func(ctx context.Context, in *FormularioIDInput) (*FormularioOutput, error) {
		return salidaFormulario(svc.ObtenerFormulario(ctx, in.ID))
	}))

	huma.Register(api, conPermiso(huma.Operation{
		OperationID: "actualizarFormulario",
		Method:      http.MethodPatch,
		Path:        "/api/formularios/{id}",
		Summary:     "Modifica los metadatos de un formulario",
		Description: "Cambia nombre, descripción, categoría o etiquetas. Solo se modifican los campos enviados. Un formulario archivado responde 409 (RF-FOR-03).",
		Tags:        []string{tagFormularios},
		Errors:      errMutacion,
	}, permisoFormulariosAdministrar), disponible(svc, func(ctx context.Context, in *ActualizarFormularioInput) (*FormularioOutput, error) {
		identidad, _ := IdentidadDesdeContexto(ctx)
		return salidaFormulario(svc.ActualizarFormulario(ctx, service.ActualizarFormularioEntrada{
			ID: in.ID, Nombre: in.Body.Nombre, Descripcion: in.Body.Descripcion,
			Categoria: in.Body.Categoria, Etiquetas: in.Body.Etiquetas,
			RespuestaUnica: in.Body.RespuestaUnica,
			ActorID:        identidad.UsuarioID,
		}))
	}))

	huma.Register(api, conPermiso(huma.Operation{
		OperationID: "archivarFormulario",
		Method:      http.MethodPost,
		Path:        "/api/formularios/{id}/archivar",
		Summary:     "Archiva un formulario",
		Description: "Pasa el formulario a archivado: deja de aceptar versiones y respuestas nuevas. No hay borrado físico (RF-FOR-03, RN-FOR-01). Es idempotente.",
		Tags:        []string{tagFormularios},
		Errors:      errConsulta,
	}, permisoFormulariosAdministrar), disponible(svc, func(ctx context.Context, in *FormularioIDInput) (*FormularioOutput, error) {
		identidad, _ := IdentidadDesdeContexto(ctx)
		return salidaFormulario(svc.ArchivarFormulario(ctx, in.ID, identidad.UsuarioID))
	}))

	huma.Register(api, conPermiso(huma.Operation{
		OperationID:   "crearVersion",
		Method:        http.MethodPost,
		Path:          "/api/formularios/{id}/versiones",
		Summary:       "Crea una versión en borrador",
		Description:   "Crea el borrador de la próxima versión. Sin cuerpo copia la última versión. Si ya existe un borrador responde 409 (RF-FOR-04, RN-FOR-02).",
		Tags:          []string{tagVersiones},
		DefaultStatus: http.StatusCreated,
		MaxBodyBytes:  maxBytesVersion,
		Errors:        errMutacion,
	}, permisoFormulariosAdministrar), disponible(svc, func(ctx context.Context, in *CrearVersionInput) (*VersionOutput, error) {
		identidad, _ := IdentidadDesdeContexto(ctx)
		entrada := service.CrearVersionEntrada{FormularioID: in.ID, ActorID: identidad.UsuarioID}
		if in.Body != nil {
			entrada.Esquema, entrada.EsquemaUI, entrada.Notas = in.Body.Esquema, in.Body.EsquemaUI, in.Body.Notas
		}
		return salidaVersion(svc.CrearVersion(ctx, entrada))
	}))

	huma.Register(api, conPermiso(huma.Operation{
		OperationID: "listarVersiones",
		Method:      http.MethodGet,
		Path:        "/api/formularios/{id}/versiones",
		Summary:     "Lista las versiones de un formulario",
		Description: "Lista las versiones del formulario, la más nueva primero (RF-FOR-06).",
		Tags:        []string{tagVersiones},
		Errors:      errConsulta,
	}, permisoAutenticado), disponible(svc, func(ctx context.Context, in *ListarVersionesInput) (*ListarVersionesOutput, error) {
		pagina, err := svc.ListarVersiones(ctx, service.FiltroVersiones{
			FormularioID: in.ID, Estado: service.EstadoVersion(in.Estado),
			Limite: in.Limite, Desplazamiento: in.Desplazamiento,
		})
		if err != nil {
			return nil, traducirErrorFormularios(err)
		}
		salida := &ListarVersionesOutput{}
		salida.Body.Elementos = make([]VersionDTO, 0, len(pagina.Elementos))
		for _, v := range pagina.Elementos {
			salida.Body.Elementos = append(salida.Body.Elementos, aVersionDTO(v))
		}
		salida.Body.Total, salida.Body.Limite, salida.Body.Desplazamiento = pagina.Total, pagina.Limite, pagina.Desplazamiento
		return salida, nil
	}))

	huma.Register(api, conPermiso(huma.Operation{
		OperationID: "obtenerVersion",
		Method:      http.MethodGet,
		Path:        "/api/formularios/{id}/versiones/{version_id}",
		Summary:     "Obtiene una versión",
		Description: "Devuelve una versión con su esquema y esquema_ui, para renderizarla o inspeccionarla (RF-FOR-06).",
		Tags:        []string{tagVersiones},
		Errors:      errConsulta,
	}, permisoAutenticado), disponible(svc, func(ctx context.Context, in *VersionIDInput) (*VersionOutput, error) {
		return salidaVersion(svc.ObtenerVersion(ctx, in.ID, in.VersionID))
	}))

	huma.Register(api, conPermiso(huma.Operation{
		OperationID:  "editarVersion",
		Method:       http.MethodPut,
		Path:         "/api/formularios/{id}/versiones/{version_id}",
		Summary:      "Edita una versión en borrador",
		Description:  "Reemplaza esquema, esquema_ui y notas de un borrador. Una versión publicada responde 409 (RF-FOR-04, RN-FOR-01).",
		Tags:         []string{tagVersiones},
		MaxBodyBytes: maxBytesVersion,
		Errors:       errMutacion,
	}, permisoFormulariosAdministrar), disponible(svc, func(ctx context.Context, in *EditarVersionInput) (*VersionOutput, error) {
		identidad, _ := IdentidadDesdeContexto(ctx)
		return salidaVersion(svc.EditarVersion(ctx, service.EditarVersionEntrada{
			FormularioID: in.ID, VersionID: in.VersionID,
			Esquema: in.Body.Esquema, EsquemaUI: in.Body.EsquemaUI, Notas: in.Body.Notas,
			ActorID: identidad.UsuarioID,
		}))
	}))

	huma.Register(api, conPermiso(huma.Operation{
		OperationID: "publicarVersion",
		Method:      http.MethodPost,
		Path:        "/api/formularios/{id}/versiones/{version_id}/publicar",
		Summary:     "Publica una versión en borrador",
		Description: "Valida el esquema y deja la versión publicada e inmutable. Publicar una versión ya publicada responde 409 (RF-FOR-05, RN-FOR-01).",
		Tags:        []string{tagVersiones},
		Errors:      errMutacion,
	}, permisoFormulariosAdministrar), disponible(svc, func(ctx context.Context, in *VersionIDInput) (*VersionOutput, error) {
		identidad, _ := IdentidadDesdeContexto(ctx)
		return salidaVersion(svc.PublicarVersion(ctx, in.ID, in.VersionID, identidad.UsuarioID))
	}))

	documentar422(api, http.MethodPut, "/api/formularios/{id}/versiones/{version_id}",
		"El esquema enviado no es válido", ejemplosEsquemaInvalido())
	documentar422(api, http.MethodPost, "/api/formularios/{id}/versiones/{version_id}/publicar",
		"El esquema del borrador no es válido", ejemplosEsquemaInvalido())
}

func salidaFormulario(f service.Formulario, err error) (*FormularioOutput, error) {
	if err != nil {
		return nil, traducirErrorFormularios(err)
	}
	return &FormularioOutput{Body: aFormularioDTO(f)}, nil
}

func salidaVersion(v service.Version, err error) (*VersionOutput, error) {
	if err != nil {
		return nil, traducirErrorFormularios(err)
	}
	return &VersionOutput{Body: aVersionDTO(v)}, nil
}

// traducirErrorFormularios convierte errores del service en RFC 9457 sin detalles internos
// (MF-41). Los errores de validación y los desconocidos los resuelve traducirErrorServicio.
func traducirErrorFormularios(err error) error {
	switch {
	case errors.Is(err, service.ErrFormularioNoEncontrado):
		return huma.Error404NotFound("El formulario solicitado no existe.")
	case errors.Is(err, service.ErrVersionNoEncontrada):
		return huma.Error404NotFound("La versión solicitada no existe en este formulario.")
	case errors.Is(err, service.ErrVersionInmutable):
		return huma.Error409Conflict("La versión ya fue publicada y no puede modificarse.")
	case errors.Is(err, service.ErrBorradorExistente):
		return huma.Error409Conflict("El formulario ya tiene una versión en borrador; edítela o publíquela primero.")
	case errors.Is(err, service.ErrNumeroVersionDuplicado):
		return huma.Error409Conflict("Otra solicitud creó una versión al mismo tiempo; vuelva a intentarlo.")
	case errors.Is(err, service.ErrFormularioArchivado):
		return huma.Error409Conflict("El formulario está archivado y no admite cambios.")
	case errors.Is(err, service.ErrCodigoDuplicado):
		return huma.Error409Conflict("Ya existe un formulario con ese código.")
	default:
		return traducirErrorServicio(err)
	}
}

func aFormularioDTO(f service.Formulario) FormularioDTO {
	dto := FormularioDTO{
		ID: f.ID, Codigo: f.Codigo, Nombre: f.Nombre, Descripcion: f.Descripcion, Categoria: f.Categoria,
		Etiquetas: f.Etiquetas, Estado: string(f.Estado), RespuestaUnica: f.RespuestaUnica,
		CreadoPor: f.CreadoPor,
		CreadoEn:  f.CreadoEn, ActualizadoEn: f.ActualizadoEn,
	}
	if dto.Etiquetas == nil {
		dto.Etiquetas = []string{}
	}
	if f.VersionVigente != nil {
		dto.VersionVigente = &VersionVigenteDTO{
			ID: f.VersionVigente.ID, Numero: f.VersionVigente.Numero, PublicadaEn: f.VersionVigente.PublicadaEn,
		}
	}
	return dto
}

func aVersionDTO(v service.Version) VersionDTO {
	dto := VersionDTO{
		ID: v.ID, FormularioID: v.FormularioID, Numero: v.Numero, Estado: string(v.Estado),
		Esquema: v.Esquema, EsquemaUI: v.EsquemaUI, Notas: v.Notas, CreadoPor: v.CreadoPor,
		CreadoEn: v.CreadoEn, PublicadaPor: v.PublicadaPor, PublicadaEn: v.PublicadaEn,
	}
	if dto.Esquema == nil {
		dto.Esquema = map[string]any{}
	}
	if dto.EsquemaUI == nil {
		dto.EsquemaUI = map[string]any{}
	}
	return dto
}

func ejemplosEsquemaInvalido() map[string]*huma.Example {
	return map[string]*huma.Example{
		"raiz_no_objeto": {
			Summary:     "La raíz del esquema no es un objeto",
			Description: "El esquema de un formulario siempre describe un objeto con sus campos en properties.",
			Value: ErrorValidacion{
				Type: "about:blank", Title: http.StatusText(http.StatusUnprocessableEntity),
				Status: http.StatusUnprocessableEntity, Detail: "El esquema del formulario no es válido.",
				Errors: []ErrorCampo{{
					Location: "/esquema/type", Message: `La raíz del esquema debe tener "type": "object".`, Value: "array",
				}},
			},
		},
	}
}
