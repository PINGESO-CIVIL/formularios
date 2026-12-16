package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// EstadoFormulario representa el ciclo de vida de un formulario.
type EstadoFormulario string

const (
	EstadoFormularioActivo    EstadoFormulario = "activo"
	EstadoFormularioArchivado EstadoFormulario = "archivado"
)

// EstadoVersion representa el ciclo de vida de una versión de formulario.
type EstadoVersion string

const (
	EstadoVersionBorrador  EstadoVersion = "borrador"
	EstadoVersionPublicada EstadoVersion = "publicada"
)

// Límites de los metadatos, alineados con los CHECK de 00001_esquema_inicial.sql.
const (
	maxEtiquetas       = 20
	maxLargoEtiqueta   = 40
	maxPropiedadesRaiz = 200
)

var (
	ErrFormularioNoEncontrado = errors.New("formulario no encontrado")
	ErrVersionNoEncontrada    = errors.New("versión no encontrada")
	// RN-FOR-01: una versión publicada no se edita ni se vuelve a publicar.
	ErrVersionInmutable = errors.New("la versión ya fue publicada y no puede modificarse")
	// RN-FOR-02: un formulario tiene como máximo un borrador a la vez.
	ErrBorradorExistente = errors.New("el formulario ya tiene una versión en borrador")
	// RN-FOR-03: el número de versión es único por formulario.
	ErrNumeroVersionDuplicado = errors.New("el número de versión ya existe para el formulario")
	// Un formulario archivado no admite versiones nuevas ni cambios.
	ErrFormularioArchivado = errors.New("el formulario está archivado")
	// El código de un formulario es único: identifica al formulario para el producto.
	ErrCodigoDuplicado = errors.New("ya existe un formulario con ese código")
)

// Formulario es la definición maestra de un formulario dinámico (RF-FOR-01 a 03).
type Formulario struct {
	ID string
	// Codigo es el identificador estable y opcional que elige el producto ("" si no hay).
	Codigo      string
	Nombre      string
	Descripcion string
	Categoria   string
	Etiquetas   []string
	Estado      EstadoFormulario
	// RespuestaUnica limita a una respuesta por usuario y sujeto; si es false se aceptan
	// varias (por ejemplo, un historial de decisiones).
	RespuestaUnica bool
	CreadoPor      string
	CreadoEn       time.Time
	ActualizadoEn  time.Time
	// VersionVigente es la última versión publicada, o nil si aún no hay ninguna.
	VersionVigente *ResumenVersion
}

// ResumenVersion identifica la versión publicada vigente de un formulario.
type ResumenVersion struct {
	ID          string
	Numero      int
	PublicadaEn time.Time
}

// Version es una versión de la estructura de un formulario (RF-FOR-04 a 06).
type Version struct {
	ID           string
	FormularioID string
	Numero       int
	Estado       EstadoVersion
	Esquema      map[string]any
	EsquemaUI    map[string]any
	Notas        string
	CreadoPor    string
	CreadoEn     time.Time
	PublicadaPor string
	PublicadaEn  *time.Time
}

// CrearFormularioEntrada contiene los datos para crear un formulario.
type CrearFormularioEntrada struct {
	Codigo         string
	Nombre         string
	Descripcion    string
	Categoria      string
	Etiquetas      []string
	RespuestaUnica bool
	ActorID        string
}

// ActualizarFormularioEntrada modifica solo los campos no nulos.
type ActualizarFormularioEntrada struct {
	ID          string
	Nombre      *string
	Descripcion *string
	Categoria   *string
	Etiquetas   *[]string
	// RespuestaUnica cambia la regla para las respuestas que se inicien desde ahora.
	RespuestaUnica *bool
	ActorID        string
}

// FiltroFormularios define filtros y paginación del listado de formularios.
type FiltroFormularios struct {
	Estado         EstadoFormulario
	Categoria      string
	Codigo         string
	Busqueda       string // coincidencia parcial en nombre, sin distinguir mayúsculas
	Limite         int
	Desplazamiento int
}

// PaginaFormularios agrupa un listado paginado de formularios.
type PaginaFormularios struct {
	Elementos      []Formulario
	Total          int
	Limite         int
	Desplazamiento int
}

// CrearVersionEntrada contiene los datos para crear un borrador. Si Esquema es nil, el
// borrador copia esquema, esquema_ui y notas de la última versión del formulario, o parte
// de un esquema vacío si no hay ninguna.
type CrearVersionEntrada struct {
	FormularioID string
	Esquema      map[string]any
	EsquemaUI    map[string]any
	Notas        *string
	ActorID      string
}

// EditarVersionEntrada reemplaza el contenido de un borrador.
type EditarVersionEntrada struct {
	FormularioID string
	VersionID    string
	Esquema      map[string]any
	EsquemaUI    map[string]any
	Notas        string
	ActorID      string
}

// FiltroVersiones define filtros y paginación del listado de versiones.
type FiltroVersiones struct {
	FormularioID   string
	Estado         EstadoVersion
	Limite         int
	Desplazamiento int
}

// PaginaVersiones agrupa un listado paginado de versiones.
type PaginaVersiones struct {
	Elementos      []Version
	Total          int
	Limite         int
	Desplazamiento int
}

// RepositorioFormularios es el puerto de almacenamiento de formularios y versiones.
// En el Hito 1 lo implementa internal/store/memoria; en el Hito 2, PostgreSQL.
// Las operaciones que cambian datos reciben la Auditoria y la escriben en la misma
// transacción (MF-29). Además deben hacer cumplir de forma atómica, igual que las
// restricciones de PostgreSQL:
//   - CrearFormulario: código único (ErrCodigoDuplicado).
//   - ActualizarFormulario: solo sobre un formulario activo (ErrFormularioArchivado).
//   - CrearVersion: un borrador por formulario (ErrBorradorExistente), número único
//     (ErrNumeroVersionDuplicado) y formulario activo (ErrFormularioArchivado).
//   - ActualizarVersion: solo sobre un borrador (ErrVersionInmutable).
type RepositorioFormularios interface {
	CrearFormulario(ctx context.Context, f Formulario, a Auditoria) (Formulario, error)
	ObtenerFormulario(ctx context.Context, id string) (Formulario, error)
	ActualizarFormulario(ctx context.Context, f Formulario, a Auditoria) (Formulario, error)
	ListarFormularios(ctx context.Context, filtro FiltroFormularios) ([]Formulario, int, error)
	CrearVersion(ctx context.Context, v Version, a Auditoria) (Version, error)
	ObtenerVersion(ctx context.Context, formularioID, versionID string) (Version, error)
	ActualizarVersion(ctx context.Context, v Version, a Auditoria) (Version, error)
	ListarVersiones(ctx context.Context, filtro FiltroVersiones) ([]Version, int, error)
	// SiguienteNumero devuelve 1 + el mayor número de versión del formulario.
	SiguienteNumero(ctx context.Context, formularioID string) (int, error)
	// UltimaVersion devuelve la versión de mayor número, o ErrVersionNoEncontrada.
	UltimaVersion(ctx context.Context, formularioID string) (Version, error)
}

// ServicioFormularios es el contrato de negocio que consumen los handlers HTTP.
type ServicioFormularios interface {
	CrearFormulario(ctx context.Context, e CrearFormularioEntrada) (Formulario, error)
	ObtenerFormulario(ctx context.Context, id string) (Formulario, error)
	ActualizarFormulario(ctx context.Context, e ActualizarFormularioEntrada) (Formulario, error)
	ArchivarFormulario(ctx context.Context, id, actorID string) (Formulario, error)
	ListarFormularios(ctx context.Context, filtro FiltroFormularios) (PaginaFormularios, error)
	CrearVersion(ctx context.Context, e CrearVersionEntrada) (Version, error)
	ObtenerVersion(ctx context.Context, formularioID, versionID string) (Version, error)
	EditarVersion(ctx context.Context, e EditarVersionEntrada) (Version, error)
	PublicarVersion(ctx context.Context, formularioID, versionID, actorID string) (Version, error)
	ListarVersiones(ctx context.Context, filtro FiltroVersiones) (PaginaVersiones, error)
}

// Formularios implementa ServicioFormularios sobre un RepositorioFormularios.
type Formularios struct {
	repo  RepositorioFormularios
	ahora func() time.Time
}

// NuevoServicioFormularios construye el servicio de formularios y versiones.
func NuevoServicioFormularios(repo RepositorioFormularios) *Formularios {
	return &Formularios{repo: repo, ahora: horaActualUTC}
}

// actorOSimulado devuelve el actor recibido o, mientras no exista el middleware JWT, el
// actor simulado del Hito 1.
// TODO(integracion): tomar el claim sub del JWT validado por usuarios-roles
// (docs/preguntas-abiertas.md #2, issue #7).
func actorOSimulado(actor string) string {
	if strings.TrimSpace(actor) == "" {
		return ActorSimuladoDefecto
	}
	return actor
}

func (s *Formularios) CrearFormulario(ctx context.Context, e CrearFormularioEntrada) (Formulario, error) {
	etiquetas, err := normalizarEtiquetas(e.Etiquetas)
	if err != nil {
		return Formulario{}, err
	}
	id, err := nuevoUUID()
	if err != nil {
		return Formulario{}, err
	}
	instante := s.ahora()
	actor := actorOSimulado(e.ActorID)
	return s.repo.CrearFormulario(ctx, Formulario{
		ID:             id,
		Codigo:         strings.TrimSpace(e.Codigo),
		Nombre:         strings.TrimSpace(e.Nombre),
		Descripcion:    e.Descripcion,
		Categoria:      e.Categoria,
		Etiquetas:      etiquetas,
		Estado:         EstadoFormularioActivo,
		RespuestaUnica: e.RespuestaUnica,
		CreadoPor:      actor,
		CreadoEn:       instante,
		ActualizadoEn:  instante,
	}, auditoria(ctx, actor, AccionCrear, RecursoFormulario, id))
}

func (s *Formularios) ObtenerFormulario(ctx context.Context, id string) (Formulario, error) {
	return s.repo.ObtenerFormulario(ctx, id)
}

func (s *Formularios) ActualizarFormulario(ctx context.Context, e ActualizarFormularioEntrada) (Formulario, error) {
	actual, err := s.formularioActivo(ctx, e.ID)
	if err != nil {
		return Formulario{}, err
	}
	if e.Nombre != nil {
		actual.Nombre = strings.TrimSpace(*e.Nombre)
	}
	if e.Descripcion != nil {
		actual.Descripcion = *e.Descripcion
	}
	if e.Categoria != nil {
		actual.Categoria = *e.Categoria
	}
	if e.Etiquetas != nil {
		etiquetas, err := normalizarEtiquetas(*e.Etiquetas)
		if err != nil {
			return Formulario{}, err
		}
		actual.Etiquetas = etiquetas
	}
	if e.RespuestaUnica != nil {
		actual.RespuestaUnica = *e.RespuestaUnica
	}
	actual.ActualizadoEn = s.ahora()
	return s.repo.ActualizarFormulario(ctx, actual,
		auditoria(ctx, actorOSimulado(e.ActorID), AccionActualizar, RecursoFormulario, actual.ID))
}

// ArchivarFormulario es idempotente: archivar un formulario ya archivado lo devuelve igual.
// Nunca se borra físicamente (RN-FOR-01).
func (s *Formularios) ArchivarFormulario(ctx context.Context, id, actorID string) (Formulario, error) {
	actual, err := s.repo.ObtenerFormulario(ctx, id)
	if err != nil {
		return Formulario{}, err
	}
	if actual.Estado == EstadoFormularioArchivado {
		return actual, nil
	}
	actual.Estado = EstadoFormularioArchivado
	actual.ActualizadoEn = s.ahora()
	return s.repo.ActualizarFormulario(ctx, actual,
		auditoria(ctx, actorOSimulado(actorID), AccionArchivar, RecursoFormulario, actual.ID))
}

func (s *Formularios) ListarFormularios(ctx context.Context, filtro FiltroFormularios) (PaginaFormularios, error) {
	filtro.Limite, filtro.Desplazamiento = normalizarPagina(filtro.Limite, filtro.Desplazamiento)
	elementos, total, err := s.repo.ListarFormularios(ctx, filtro)
	if err != nil {
		return PaginaFormularios{}, err
	}
	if elementos == nil {
		elementos = []Formulario{}
	}
	return PaginaFormularios{
		Elementos: elementos, Total: total, Limite: filtro.Limite, Desplazamiento: filtro.Desplazamiento,
	}, nil
}

func (s *Formularios) CrearVersion(ctx context.Context, e CrearVersionEntrada) (Version, error) {
	if _, err := s.formularioActivo(ctx, e.FormularioID); err != nil {
		return Version{}, err
	}

	nueva := Version{
		FormularioID: e.FormularioID,
		Estado:       EstadoVersionBorrador,
		Esquema:      e.Esquema,
		EsquemaUI:    e.EsquemaUI,
		CreadoPor:    actorOSimulado(e.ActorID),
		CreadoEn:     s.ahora(),
	}
	if e.Esquema == nil {
		ultima, err := s.repo.UltimaVersion(ctx, e.FormularioID)
		switch {
		case err == nil:
			nueva.Esquema, nueva.EsquemaUI, nueva.Notas = ultima.Esquema, ultima.EsquemaUI, ultima.Notas
		case errors.Is(err, ErrVersionNoEncontrada):
			nueva.Esquema = map[string]any{"type": "object", "properties": map[string]any{}}
		default:
			return Version{}, err
		}
	}
	if e.EsquemaUI != nil {
		nueva.EsquemaUI = e.EsquemaUI
	}
	if nueva.EsquemaUI == nil {
		nueva.EsquemaUI = map[string]any{}
	}
	if e.Notas != nil {
		nueva.Notas = *e.Notas
	}
	if err := validarEsquema(nueva.Esquema); err != nil {
		return Version{}, err
	}
	if err := ValidarEsquemaUI(nueva.EsquemaUI); err != nil {
		return Version{}, err
	}

	numero, err := s.repo.SiguienteNumero(ctx, e.FormularioID)
	if err != nil {
		return Version{}, err
	}
	id, err := nuevoUUID()
	if err != nil {
		return Version{}, err
	}
	nueva.ID, nueva.Numero = id, numero
	// El repositorio rechaza de forma atómica un segundo borrador (RN-FOR-02) y un número
	// repetido (RN-FOR-03), como los índices únicos de PostgreSQL.
	return s.repo.CrearVersion(ctx, nueva,
		auditoria(ctx, nueva.CreadoPor, AccionCrear, RecursoVersion, id))
}

func (s *Formularios) ObtenerVersion(ctx context.Context, formularioID, versionID string) (Version, error) {
	if _, err := s.repo.ObtenerFormulario(ctx, formularioID); err != nil {
		return Version{}, err
	}
	return s.repo.ObtenerVersion(ctx, formularioID, versionID)
}

func (s *Formularios) EditarVersion(ctx context.Context, e EditarVersionEntrada) (Version, error) {
	actual, err := s.borradorEditable(ctx, e.FormularioID, e.VersionID)
	if err != nil {
		return Version{}, err
	}
	if err := validarEsquema(e.Esquema); err != nil {
		return Version{}, err
	}
	if err := ValidarEsquemaUI(e.EsquemaUI); err != nil {
		return Version{}, err
	}
	actual.Esquema = e.Esquema
	actual.EsquemaUI = e.EsquemaUI
	if actual.EsquemaUI == nil {
		actual.EsquemaUI = map[string]any{}
	}
	actual.Notas = e.Notas
	return s.repo.ActualizarVersion(ctx, actual,
		auditoria(ctx, actorOSimulado(e.ActorID), AccionEditar, RecursoVersion, actual.ID))
}

func (s *Formularios) PublicarVersion(ctx context.Context, formularioID, versionID, actorID string) (Version, error) {
	actual, err := s.borradorEditable(ctx, formularioID, versionID)
	if err != nil {
		return Version{}, err
	}
	// Meta-validación JSON Schema 2020-12, sin referencias externas y con límites de
	// tamaño y profundidad (RN-FOR-08, issue #10).
	if err := validarEsquema(actual.Esquema); err != nil {
		return Version{}, err
	}
	if err := ValidarEsquemaUI(actual.EsquemaUI); err != nil {
		return Version{}, err
	}
	// Un borrador puede quedar a medio editar; lo publicado es inmutable y debe calzar.
	if err := validarReferenciasUI(actual.Esquema, actual.EsquemaUI); err != nil {
		return Version{}, err
	}
	instante := s.ahora()
	actual.Estado = EstadoVersionPublicada
	actual.PublicadaPor = actorOSimulado(actorID)
	actual.PublicadaEn = &instante
	return s.repo.ActualizarVersion(ctx, actual,
		auditoria(ctx, actual.PublicadaPor, AccionPublicar, RecursoVersion, actual.ID))
}

func (s *Formularios) ListarVersiones(ctx context.Context, filtro FiltroVersiones) (PaginaVersiones, error) {
	if _, err := s.repo.ObtenerFormulario(ctx, filtro.FormularioID); err != nil {
		return PaginaVersiones{}, err
	}
	filtro.Limite, filtro.Desplazamiento = normalizarPagina(filtro.Limite, filtro.Desplazamiento)
	elementos, total, err := s.repo.ListarVersiones(ctx, filtro)
	if err != nil {
		return PaginaVersiones{}, err
	}
	if elementos == nil {
		elementos = []Version{}
	}
	return PaginaVersiones{
		Elementos: elementos, Total: total, Limite: filtro.Limite, Desplazamiento: filtro.Desplazamiento,
	}, nil
}

// formularioActivo obtiene el formulario y rechaza cambios si está archivado.
func (s *Formularios) formularioActivo(ctx context.Context, id string) (Formulario, error) {
	f, err := s.repo.ObtenerFormulario(ctx, id)
	if err != nil {
		return Formulario{}, err
	}
	if f.Estado == EstadoFormularioArchivado {
		return Formulario{}, ErrFormularioArchivado
	}
	return f, nil
}

// borradorEditable obtiene una versión que todavía puede editarse o publicarse.
func (s *Formularios) borradorEditable(ctx context.Context, formularioID, versionID string) (Version, error) {
	if _, err := s.formularioActivo(ctx, formularioID); err != nil {
		return Version{}, err
	}
	v, err := s.repo.ObtenerVersion(ctx, formularioID, versionID)
	if err != nil {
		return Version{}, err
	}
	if v.Estado == EstadoVersionPublicada {
		return Version{}, ErrVersionInmutable // RN-FOR-01
	}
	return v, nil
}

// validarEsquemaBasico exige que el esquema describa un objeto con propiedades.
func validarEsquemaBasico(esquema map[string]any) error {
	var errores []ErrorCampo
	if tipo, _ := esquema["type"].(string); tipo != "object" {
		errores = append(errores, ErrorCampo{
			Puntero: "/esquema/type",
			Mensaje: `La raíz del esquema debe tener "type": "object".`,
			Valor:   esquema["type"],
		})
	}
	if props, existe := esquema["properties"]; existe {
		mapa, ok := props.(map[string]any)
		switch {
		case !ok:
			errores = append(errores, ErrorCampo{
				Puntero: "/esquema/properties",
				Mensaje: "Las propiedades del esquema deben ser un objeto.",
			})
		case len(mapa) > maxPropiedadesRaiz:
			errores = append(errores, ErrorCampo{
				Puntero: "/esquema/properties",
				Mensaje: fmt.Sprintf("El esquema no puede tener más de %d campos en la raíz.", maxPropiedadesRaiz),
			})
		}
	}
	if len(errores) > 0 {
		return &ErrorValidacion{Detalle: "El esquema del formulario no es válido.", Errores: errores}
	}
	return nil
}

// normalizarEtiquetas recorta espacios, quita vacías y duplicadas y aplica los límites.
func normalizarEtiquetas(etiquetas []string) ([]string, error) {
	resultado := make([]string, 0, len(etiquetas))
	vistas := map[string]bool{}
	var errores []ErrorCampo
	for i, e := range etiquetas {
		e = strings.TrimSpace(e)
		if e == "" || vistas[e] {
			continue
		}
		if utf8.RuneCountInString(e) > maxLargoEtiqueta {
			errores = append(errores, ErrorCampo{
				Puntero: fmt.Sprintf("/etiquetas/%d", i),
				Mensaje: fmt.Sprintf("Cada etiqueta puede tener como máximo %d caracteres.", maxLargoEtiqueta),
			})
			continue
		}
		vistas[e] = true
		resultado = append(resultado, e)
	}
	if len(resultado) > maxEtiquetas {
		errores = append(errores, ErrorCampo{
			Puntero: "/etiquetas",
			Mensaje: fmt.Sprintf("Se permiten como máximo %d etiquetas.", maxEtiquetas),
		})
	}
	if len(errores) > 0 {
		return nil, &ErrorValidacion{Detalle: "La solicitud contiene campos inválidos.", Errores: errores}
	}
	return resultado, nil
}

// normalizarPagina aplica los valores por defecto y máximos de paginación.
func normalizarPagina(limite, desplazamiento int) (int, int) {
	if limite <= 0 {
		limite = limitePorDefecto
	}
	if limite > limiteMaximo {
		limite = limiteMaximo
	}
	if desplazamiento < 0 {
		desplazamiento = 0
	}
	return limite, desplazamiento
}
