package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// EstadoRespuesta representa el estado del ciclo de vida de una respuesta.
type EstadoRespuesta string

const (
	EstadoBorrador EstadoRespuesta = "borrador"
	EstadoEnviada  EstadoRespuesta = "enviada"
)

// ActorSimuladoDefecto es el UUID de respaldo usado únicamente en pruebas unitarias
// cuando no se inyecta un ActorID explícito; en HTTP el middleware JWT exige siempre sub.
const ActorSimuladoDefecto = "99999999-9999-4999-8999-999999999999"

const (
	limitePorDefecto = 20
	limiteMaximo     = 100
)

var (
	ErrNoEncontrada            = errors.New("respuesta no encontrada")
	ErrConflictoEstado         = errors.New("la respuesta ya fue enviada y no puede modificarse")
	ErrVersionNoPublicada      = errors.New("solo se puede responder sobre una versión publicada de un formulario activo")
	ErrSinPermiso              = errors.New("no tiene permiso para acceder a esta respuesta")
	ErrRespuestaUnicaDuplicada = errors.New("ya existe una respuesta para este usuario y sujeto en este formulario")
)

// ErrorCampo describe un error de validación asociado a un campo específico.
type ErrorCampo struct {
	Puntero string
	Mensaje string
	Valor   any
}

// ErrorValidacion agrupa los errores de validación por campo (HTTP 422).
type ErrorValidacion struct {
	Detalle string
	Errores []ErrorCampo
}

func (e *ErrorValidacion) Error() string {
	if e.Detalle != "" {
		return e.Detalle
	}
	return "los datos de la respuesta no son válidos"
}

// Respuesta representa el modelo de negocio de una respuesta de formulario.
type Respuesta struct {
	ID            string
	FormularioID  string
	VersionID     string
	Estado        EstadoRespuesta
	SujetoTipo    string
	SujetoID      string
	Datos         map[string]any
	HashContenido string
	CreadoPor     string
	CreadoEn      time.Time
	ActualizadoEn time.Time
	EnviadaEn     *time.Time
}

// IniciarRespuestaEntrada contiene los datos necesarios para crear un borrador de respuesta.
type IniciarRespuestaEntrada struct {
	FormularioID string
	VersionID    string
	SujetoTipo   string
	SujetoID     string
	Datos        map[string]any
	ActorID      string
}

// GuardarBorradorEntrada contiene los datos para actualizar una respuesta en borrador.
type GuardarBorradorEntrada struct {
	ID      string
	Datos   map[string]any
	ActorID string
}

// EnviarRespuestaEntrada contiene los datos para validar y enviar definitivamente una respuesta.
type EnviarRespuestaEntrada struct {
	ID      string
	Datos   map[string]any
	ActorID string
}

// ObtenerRespuestaEntrada contiene los datos y contexto de autorización para consultar una respuesta.
type ObtenerRespuestaEntrada struct {
	ID              string
	ActorID         string
	EsAdministrador bool
}

// FiltroRespuestas define filtros y paginación para consultar respuestas.
type FiltroRespuestas struct {
	FormularioID    string
	VersionID       string
	Estado          EstadoRespuesta
	SujetoTipo      string
	SujetoID        string
	Limite          int
	Desplazamiento  int
	ActorID         string
	EsAdministrador bool
}

// PaginaRespuestas agrupa los resultados paginados de un listado de respuestas.
type PaginaRespuestas struct {
	Elementos      []Respuesta
	Total          int
	Limite         int
	Desplazamiento int
}

// ConsultorFormularioVersion permite al servicio de respuestas consultar el estado del
// formulario y el esquema de la versión sin acoplarse al repositorio completo.
type ConsultorFormularioVersion interface {
	ObtenerFormulario(ctx context.Context, id string) (Formulario, error)
	ObtenerVersion(ctx context.Context, formularioID, versionID string) (Version, error)
}

// RepositorioRespuestas define el puerto de almacenamiento de respuestas.
// Las operaciones de escritura reciben la Auditoria y la registran en la misma transacción (MF-29).
// Además hacen cumplir de forma atómica, igual que PostgreSQL:
//   - Crear: formulario activo, versión publicada y respuesta_unica por sujeto (ErrRespuestaUnicaDuplicada).
//   - ActualizarBorrador: solo sobre estado borrador (ErrConflictoEstado) y formulario activo.
//   - Enviar: transición atómica borrador -> enviada con guarda WHERE estado = 'borrador' (MF-27).
type RepositorioRespuestas interface {
	Crear(ctx context.Context, r Respuesta, unica bool, a Auditoria) (Respuesta, error)
	ObtenerPorID(ctx context.Context, id string) (Respuesta, error)
	ActualizarBorrador(ctx context.Context, r Respuesta, a Auditoria) (Respuesta, error)
	Enviar(ctx context.Context, r Respuesta, a Auditoria) (Respuesta, error)
	Listar(ctx context.Context, filtro FiltroRespuestas) ([]Respuesta, int, error)
}

// ServicioRespuestas define el contrato de negocio consumido por los handlers HTTP.
type ServicioRespuestas interface {
	Iniciar(ctx context.Context, entrada IniciarRespuestaEntrada) (Respuesta, error)
	GuardarBorrador(ctx context.Context, entrada GuardarBorradorEntrada) (Respuesta, error)
	Enviar(ctx context.Context, entrada EnviarRespuestaEntrada) (Respuesta, error)
	Obtener(ctx context.Context, entrada ObtenerRespuestaEntrada) (Respuesta, error)
	Listar(ctx context.Context, filtro FiltroRespuestas) (PaginaRespuestas, error)
}

// Respuestas implementa ServicioRespuestas con validación JSON Schema 2020-12,
// control de autoría por sub, inmutabilidad y auditoría transaccional (issue #11).
type Respuestas struct {
	repo        RepositorioRespuestas
	formularios ConsultorFormularioVersion
	ahora       func() time.Time
}

// NuevoServicioRespuestas construye el servicio real de respuestas.
func NuevoServicioRespuestas(repo RepositorioRespuestas, formularios ConsultorFormularioVersion) *Respuestas {
	return &Respuestas{
		repo:        repo,
		formularios: formularios,
		ahora:       horaActualUTC,
	}
}

func horaActualUTC() time.Time {
	return time.Now().UTC()
}

// Iniciar crea una respuesta en borrador solo sobre una versión publicada de un formulario activo
// (RF-FOR-07, RN-FOR-05, RN-FOR-12). Valida en modo parcial los datos iniciales si se envían.
func (s *Respuestas) Iniciar(ctx context.Context, entrada IniciarRespuestaEntrada) (Respuesta, error) {
	formulario, version, err := s.versionPublicadaDeFormularioActivo(ctx, entrada.FormularioID, entrada.VersionID)
	if err != nil {
		return Respuesta{}, err
	}

	datos := entrada.Datos
	if datos == nil {
		datos = map[string]any{}
	}
	if len(datos) > 0 {
		if err := ValidarDatos(version.Esquema, datos, ValidacionParcial); err != nil {
			return Respuesta{}, err
		}
	}

	id, err := nuevoUUID()
	if err != nil {
		return Respuesta{}, err
	}

	actor := actorOSimulado(entrada.ActorID)
	instante := s.ahora()
	nueva := Respuesta{
		ID:            id,
		FormularioID:  entrada.FormularioID,
		VersionID:     entrada.VersionID,
		Estado:        EstadoBorrador,
		SujetoTipo:    entrada.SujetoTipo,
		SujetoID:      entrada.SujetoID,
		Datos:         datos,
		CreadoPor:     actor,
		CreadoEn:      instante,
		ActualizadoEn: instante,
	}

	return s.repo.Crear(ctx, nueva, formulario.RespuestaUnica,
		auditoria(ctx, actor, AccionCrear, RecursoRespuesta, id))
}

// GuardarBorrador actualiza el avance de un borrador propio aplicando validación parcial
// (tipos y formatos sí, obligatorios no; RF-FOR-08, RN-FOR-04, RN-FOR-05, RN-FOR-09).
func (s *Respuestas) GuardarBorrador(ctx context.Context, entrada GuardarBorradorEntrada) (Respuesta, error) {
	actual, err := s.repo.ObtenerPorID(ctx, entrada.ID)
	if err != nil {
		return Respuesta{}, err
	}

	// RN-FOR-09 / MF-14: verificar autoría antes de exponer estado o validar contenido.
	if actor := strings.TrimSpace(entrada.ActorID); actor != "" && actual.CreadoPor != actor {
		return Respuesta{}, ErrSinPermiso
	}

	// RN-FOR-04: una respuesta enviada es inmutable.
	if actual.Estado == EstadoEnviada {
		return Respuesta{}, ErrConflictoEstado
	}

	// RN-FOR-05: la versión debe seguir publicada y el formulario activo.
	_, version, err := s.versionPublicadaDeFormularioActivo(ctx, actual.FormularioID, actual.VersionID)
	if err != nil {
		return Respuesta{}, err
	}

	datos := entrada.Datos
	if datos == nil {
		datos = map[string]any{}
	}
	if err := ValidarDatos(version.Esquema, datos, ValidacionParcial); err != nil {
		return Respuesta{}, err
	}

	actual.Datos = datos
	actual.ActualizadoEn = s.ahora()

	return s.repo.ActualizarBorrador(ctx, actual,
		auditoria(ctx, actorOSimulado(entrada.ActorID), AccionEditar, RecursoRespuesta, actual.ID))
}

// Enviar valida el contenido en modo completo contra el JSON Schema 2020-12 de la versión,
// fija hash_contenido y enviada_en y transiciona borrador -> enviada de forma atómica
// (RF-FOR-09, RN-FOR-04, RN-FOR-05, RN-FOR-06, RN-FOR-07, RN-FOR-09, MF-27).
func (s *Respuestas) Enviar(ctx context.Context, entrada EnviarRespuestaEntrada) (Respuesta, error) {
	actual, err := s.repo.ObtenerPorID(ctx, entrada.ID)
	if err != nil {
		return Respuesta{}, err
	}

	// RN-FOR-09 / MF-14: verificar autoría antes de validar o exponer el estado.
	if actor := strings.TrimSpace(entrada.ActorID); actor != "" && actual.CreadoPor != actor {
		return Respuesta{}, ErrSinPermiso
	}

	// RN-FOR-04 y RN-FOR-07: una respuesta ya enviada no puede reenviarse.
	if actual.Estado == EstadoEnviada {
		return Respuesta{}, ErrConflictoEstado
	}

	// RN-FOR-05: no se puede enviar sobre una versión en borrador o formulario archivado.
	_, version, err := s.versionPublicadaDeFormularioActivo(ctx, actual.FormularioID, actual.VersionID)
	if err != nil {
		return Respuesta{}, err
	}

	datosAValidar := actual.Datos
	if entrada.Datos != nil {
		datosAValidar = entrada.Datos
	}
	if datosAValidar == nil {
		datosAValidar = map[string]any{}
	}

	// RN-FOR-06 / MF-25: validación completa contra el JSON Schema 2020-12 de la versión.
	if err := ValidarDatos(version.Esquema, datosAValidar, ValidacionCompleta); err != nil {
		return Respuesta{}, err
	}

	hash, err := calcularHashContenido(datosAValidar)
	if err != nil {
		return Respuesta{}, err
	}

	instante := s.ahora()
	actual.Datos = datosAValidar
	actual.Estado = EstadoEnviada
	actual.HashContenido = hash
	actual.ActualizadoEn = instante
	actual.EnviadaEn = &instante

	return s.repo.Enviar(ctx, actual,
		auditoria(ctx, actorOSimulado(entrada.ActorID), AccionEnviar, RecursoRespuesta, actual.ID))
}

func (s *Respuestas) Obtener(ctx context.Context, entrada ObtenerRespuestaEntrada) (Respuesta, error) {
	resp, err := s.repo.ObtenerPorID(ctx, entrada.ID)
	if err != nil {
		return Respuesta{}, err
	}

	// RN-FOR-09 / MF-14: sin respuestas:administrar, solo se permite consultar las propias.
	if actor := strings.TrimSpace(entrada.ActorID); actor != "" && !entrada.EsAdministrador && resp.CreadoPor != actor {
		return Respuesta{}, ErrSinPermiso
	}
	return resp, nil
}

func (s *Respuestas) Listar(ctx context.Context, filtro FiltroRespuestas) (PaginaRespuestas, error) {
	filtro.ActorID = strings.TrimSpace(filtro.ActorID)
	filtro.Limite, filtro.Desplazamiento = normalizarPagina(filtro.Limite, filtro.Desplazamiento)

	elementos, total, err := s.repo.Listar(ctx, filtro)
	if err != nil {
		return PaginaRespuestas{}, err
	}
	if elementos == nil {
		elementos = []Respuesta{}
	}

	return PaginaRespuestas{
		Elementos:      elementos,
		Total:          total,
		Limite:         filtro.Limite,
		Desplazamiento: filtro.Desplazamiento,
	}, nil
}

// versionPublicadaDeFormularioActivo exige que el formulario exista y esté activo y que la
// versión pertenezca al formulario y esté publicada (RN-FOR-05, MF-24).
func (s *Respuestas) versionPublicadaDeFormularioActivo(ctx context.Context, formularioID, versionID string) (Formulario, Version, error) {
	formulario, err := s.formularios.ObtenerFormulario(ctx, formularioID)
	if err != nil {
		return Formulario{}, Version{}, err
	}
	if formulario.Estado != EstadoFormularioActivo {
		return Formulario{}, Version{}, ErrVersionNoPublicada
	}
	version, err := s.formularios.ObtenerVersion(ctx, formularioID, versionID)
	if err != nil {
		return Formulario{}, Version{}, err
	}
	if version.Estado != EstadoVersionPublicada {
		return Formulario{}, Version{}, ErrVersionNoPublicada
	}
	return formulario, version, nil
}

func calcularHashContenido(datos map[string]any) (string, error) {
	crudo, err := json.Marshal(datos)
	if err != nil {
		return "", fmt.Errorf("serializar datos para hash: %w", err)
	}
	suma := sha256.Sum256(crudo)
	return "sha256:" + hex.EncodeToString(suma[:]), nil
}

func nuevoUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generar UUID: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
