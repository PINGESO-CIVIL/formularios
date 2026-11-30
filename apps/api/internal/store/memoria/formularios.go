package memoria

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
)

// Identificadores deterministas de formularios y versiones simulados que completan los
// de respuestas.go: encuesta, checklist y consentimiento (versión 1 publicada), un
// borrador de la encuesta y un formulario archivado.
const (
	IDFormularioArchivado = "10000000-0000-4000-8000-000000000004"
	IDBorradorEncuesta    = "20000000-0000-4000-8000-000000000004"
	IDVersionArchivado    = "20000000-0000-4000-8000-000000000005"
)

// RepositorioFormularios guarda formularios y versiones en memoria, seguro para uso
// concurrente. Replica las restricciones de PostgreSQL: código único, un borrador por
// formulario, número de versión único y cambios solo sobre formularios activos y
// versiones en borrador. Guarda la auditoría de cada cambio exitoso.
type RepositorioFormularios struct {
	mu          sync.RWMutex
	formularios map[string]service.Formulario
	versiones   map[string]service.Version
	auditoria   []service.Auditoria
}

// NuevoRepositorioFormularios crea el repositorio precargado con datos genéricos.
func NuevoRepositorioFormularios() *RepositorioFormularios {
	r := &RepositorioFormularios{
		formularios: map[string]service.Formulario{},
		versiones:   map[string]service.Version{},
	}
	for _, f := range formulariosIniciales() {
		r.formularios[f.ID] = f
	}
	for _, v := range versionesIniciales() {
		r.versiones[v.ID] = v
	}
	return r
}

// Auditoria devuelve una copia de los registros de auditoría, en orden de escritura.
func (r *RepositorioFormularios) Auditoria() []service.Auditoria {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return slices.Clone(r.auditoria)
}

func (r *RepositorioFormularios) CrearFormulario(_ context.Context, f service.Formulario, a service.Auditoria) (service.Formulario, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if f.Codigo != "" {
		for _, otro := range r.formularios {
			if otro.Codigo == f.Codigo {
				return service.Formulario{}, service.ErrCodigoDuplicado
			}
		}
	}
	r.formularios[f.ID] = clonarFormulario(f)
	r.auditoria = append(r.auditoria, a)
	return r.conVigente(f), nil
}

func (r *RepositorioFormularios) ObtenerFormulario(_ context.Context, id string) (service.Formulario, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	f, existe := r.formularios[id]
	if !existe {
		return service.Formulario{}, service.ErrFormularioNoEncontrado
	}
	return r.conVigente(f), nil
}

// ActualizarFormulario solo modifica formularios activos, como el UPDATE ... WHERE
// estado = 'activo' de PostgreSQL. El código no cambia después de creado.
func (r *RepositorioFormularios) ActualizarFormulario(_ context.Context, f service.Formulario, a service.Auditoria) (service.Formulario, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	actual, existe := r.formularios[f.ID]
	if !existe {
		return service.Formulario{}, service.ErrFormularioNoEncontrado
	}
	if actual.Estado == service.EstadoFormularioArchivado {
		return service.Formulario{}, service.ErrFormularioArchivado
	}
	f.Codigo = actual.Codigo
	f.VersionVigente = nil // se calcula, no se guarda
	r.formularios[f.ID] = clonarFormulario(f)
	r.auditoria = append(r.auditoria, a)
	return r.conVigente(f), nil
}

func (r *RepositorioFormularios) ListarFormularios(_ context.Context, filtro service.FiltroFormularios) ([]service.Formulario, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	busqueda := strings.ToLower(strings.TrimSpace(filtro.Busqueda))
	var todos []service.Formulario
	for _, f := range r.formularios {
		if filtro.Estado != "" && f.Estado != filtro.Estado {
			continue
		}
		if filtro.Categoria != "" && f.Categoria != filtro.Categoria {
			continue
		}
		if filtro.Codigo != "" && f.Codigo != filtro.Codigo {
			continue
		}
		if busqueda != "" && !strings.Contains(strings.ToLower(f.Nombre), busqueda) {
			continue
		}
		todos = append(todos, r.conVigente(f))
	}
	// Más recientes primero, como el índice formularios_estado_creado_en.
	slices.SortFunc(todos, func(a, b service.Formulario) int {
		if c := b.CreadoEn.Compare(a.CreadoEn); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	return paginar(todos, filtro.Limite, filtro.Desplazamiento), len(todos), nil
}

func (r *RepositorioFormularios) CrearVersion(_ context.Context, v service.Version, a service.Auditoria) (service.Version, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	f, existe := r.formularios[v.FormularioID]
	if !existe {
		return service.Version{}, service.ErrFormularioNoEncontrado
	}
	if f.Estado == service.EstadoFormularioArchivado {
		return service.Version{}, service.ErrFormularioArchivado
	}
	for _, otra := range r.versiones {
		if otra.FormularioID != v.FormularioID {
			continue
		}
		if v.Estado == service.EstadoVersionBorrador && otra.Estado == service.EstadoVersionBorrador {
			return service.Version{}, service.ErrBorradorExistente
		}
		if otra.Numero == v.Numero {
			return service.Version{}, service.ErrNumeroVersionDuplicado
		}
	}
	r.versiones[v.ID] = clonarVersion(v)
	r.auditoria = append(r.auditoria, a)
	return clonarVersion(v), nil
}

func (r *RepositorioFormularios) ObtenerVersion(_ context.Context, formularioID, versionID string) (service.Version, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, existe := r.versiones[versionID]
	if !existe || v.FormularioID != formularioID {
		return service.Version{}, service.ErrVersionNoEncontrada
	}
	return clonarVersion(v), nil
}

// ActualizarVersion solo modifica borradores, como el UPDATE ... WHERE estado = 'borrador'
// que usará PostgreSQL (RN-FOR-01).
func (r *RepositorioFormularios) ActualizarVersion(_ context.Context, v service.Version, a service.Auditoria) (service.Version, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	actual, existe := r.versiones[v.ID]
	if !existe || actual.FormularioID != v.FormularioID {
		return service.Version{}, service.ErrVersionNoEncontrada
	}
	if actual.Estado == service.EstadoVersionPublicada {
		return service.Version{}, service.ErrVersionInmutable
	}
	r.versiones[v.ID] = clonarVersion(v)
	r.auditoria = append(r.auditoria, a)
	return clonarVersion(v), nil
}

func (r *RepositorioFormularios) ListarVersiones(_ context.Context, filtro service.FiltroVersiones) ([]service.Version, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var todas []service.Version
	for _, v := range r.versiones {
		if v.FormularioID != filtro.FormularioID || (filtro.Estado != "" && v.Estado != filtro.Estado) {
			continue
		}
		todas = append(todas, clonarVersion(v))
	}
	// Más nuevas primero.
	slices.SortFunc(todas, func(a, b service.Version) int { return b.Numero - a.Numero })
	return paginar(todas, filtro.Limite, filtro.Desplazamiento), len(todas), nil
}

func (r *RepositorioFormularios) SiguienteNumero(_ context.Context, formularioID string) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	mayor := 0
	for _, v := range r.versiones {
		if v.FormularioID == formularioID && v.Numero > mayor {
			mayor = v.Numero
		}
	}
	return mayor + 1, nil
}

func (r *RepositorioFormularios) UltimaVersion(_ context.Context, formularioID string) (service.Version, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var ultima *service.Version
	for _, v := range r.versiones {
		if v.FormularioID == formularioID && (ultima == nil || v.Numero > ultima.Numero) {
			copia := v
			ultima = &copia
		}
	}
	if ultima == nil {
		return service.Version{}, service.ErrVersionNoEncontrada
	}
	return clonarVersion(*ultima), nil
}

// conVigente devuelve una copia del formulario con su última versión publicada.
// Debe llamarse con el candado tomado.
func (r *RepositorioFormularios) conVigente(f service.Formulario) service.Formulario {
	copia := clonarFormulario(f)
	copia.VersionVigente = nil
	for _, v := range r.versiones {
		if v.FormularioID != f.ID || v.Estado != service.EstadoVersionPublicada || v.PublicadaEn == nil {
			continue
		}
		if copia.VersionVigente == nil || v.Numero > copia.VersionVigente.Numero {
			copia.VersionVigente = &service.ResumenVersion{ID: v.ID, Numero: v.Numero, PublicadaEn: *v.PublicadaEn}
		}
	}
	return copia
}

func paginar[T any](elementos []T, limite, desplazamiento int) []T {
	if desplazamiento >= len(elementos) {
		return []T{}
	}
	fin := min(desplazamiento+limite, len(elementos))
	return elementos[desplazamiento:fin]
}

func clonarFormulario(f service.Formulario) service.Formulario {
	f.Etiquetas = slices.Clone(f.Etiquetas)
	if f.Etiquetas == nil {
		f.Etiquetas = []string{}
	}
	if f.VersionVigente != nil {
		vigente := *f.VersionVigente
		f.VersionVigente = &vigente
	}
	return f
}

func clonarVersion(v service.Version) service.Version {
	v.Esquema = clonarMapa(v.Esquema)
	v.EsquemaUI = clonarMapa(v.EsquemaUI)
	if v.PublicadaEn != nil {
		t := *v.PublicadaEn
		v.PublicadaEn = &t
	}
	return v
}

// formulariosIniciales son ejemplos genéricos, sin nombres de productos reales.
func formulariosIniciales() []service.Formulario {
	f := func(id, nombre, descripcion, categoria string, etiquetas []string, estado service.EstadoFormulario, dia int) service.Formulario {
		creado := time.Date(2026, 11, dia, 9, 0, 0, 0, time.UTC)
		return service.Formulario{
			ID: id, Nombre: nombre, Descripcion: descripcion, Categoria: categoria, Etiquetas: etiquetas,
			Estado: estado, CreadoPor: service.ActorSimuladoDefecto, CreadoEn: creado, ActualizadoEn: creado,
		}
	}
	return []service.Formulario{
		f(IDFormularioEncuesta, "Encuesta de satisfacción", "Evaluación breve de una atención recibida.",
			"encuesta", []string{"satisfaccion", "atencion"}, service.EstadoFormularioActivo, 18),
		f(IDFormularioChecklist, "Checklist de revisión de equipo", "Verificación previa al uso de un equipo.",
			"checklist", []string{"mantencion"}, service.EstadoFormularioActivo, 19),
		f(IDFormularioConsentimiento, "Consentimiento de participación", "Aceptación de términos para participar.",
			"consentimiento", []string{"legal"}, service.EstadoFormularioActivo, 19),
		f(IDFormularioArchivado, "Ficha de inscripción 2025", "Ficha reemplazada; ya no acepta respuestas.",
			"ficha", []string{}, service.EstadoFormularioArchivado, 10),
	}
}

func versionesIniciales() []service.Version {
	publicada := func(id, formularioID string, dia int, esquema, esquemaUI map[string]any) service.Version {
		creado := time.Date(2026, 11, dia, 10, 0, 0, 0, time.UTC)
		publicadaEn := creado.Add(30 * time.Minute)
		return service.Version{
			ID: id, FormularioID: formularioID, Numero: 1, Estado: service.EstadoVersionPublicada,
			Esquema: esquema, EsquemaUI: esquemaUI, Notas: "Versión inicial.",
			CreadoPor: service.ActorSimuladoDefecto, CreadoEn: creado,
			PublicadaPor: service.ActorSimuladoDefecto, PublicadaEn: &publicadaEn,
		}
	}
	borradorEncuesta := service.Version{
		ID: IDBorradorEncuesta, FormularioID: IDFormularioEncuesta, Numero: 2,
		Estado: service.EstadoVersionBorrador, Esquema: esquemaEncuesta(true), EsquemaUI: esquemaUIEncuesta(true),
		Notas: "Agrega correo de contacto opcional.", CreadoPor: service.ActorSimuladoDefecto,
		CreadoEn: time.Date(2026, 11, 24, 15, 0, 0, 0, time.UTC),
	}
	return []service.Version{
		publicada(IDVersionEncuesta, IDFormularioEncuesta, 18, esquemaEncuesta(false), esquemaUIEncuesta(false)),
		borradorEncuesta,
		publicada(IDVersionChecklist, IDFormularioChecklist, 19, esquemaChecklist(), esquemaUIChecklist()),
		publicada(IDVersionConsentimiento, IDFormularioConsentimiento, 19, esquemaConsentimiento(), esquemaUIConsentimiento()),
		publicada(IDVersionArchivado, IDFormularioArchivado, 10, esquemaFicha(), map[string]any{}),
	}
}

func esquemaEncuesta(conCorreo bool) map[string]any {
	propiedades := map[string]any{
		"calificacion": map[string]any{"type": "integer", "minimum": 1, "maximum": 5, "title": "Calificación"},
		"recomendaria": map[string]any{"type": "boolean", "title": "¿Nos recomendaría?"},
		"comentario":   map[string]any{"type": "string", "maxLength": 500, "title": "Comentario"},
	}
	if conCorreo {
		propiedades["correo_contacto"] = map[string]any{"type": "string", "format": "email", "title": "Correo de contacto"}
	}
	return map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object",
		"properties": propiedades, "required": []any{"calificacion"}, "additionalProperties": false,
	}
}

func esquemaUIEncuesta(conCorreo bool) map[string]any {
	orden := []any{"calificacion", "recomendaria", "comentario"}
	campos := map[string]any{
		"calificacion": map[string]any{"widget": "escala", "etiqueta": "¿Cómo evalúa la atención?"},
		"recomendaria": map[string]any{"widget": "interruptor"},
		"comentario":   map[string]any{"widget": "area_texto", "marcador": "Cuéntenos más (opcional)"},
	}
	if conCorreo {
		orden = append(orden, "correo_contacto")
		campos["correo_contacto"] = map[string]any{
			"widget": "texto", "ayuda": "Solo si quiere que lo contactemos.",
			"visible_si": map[string]any{"campo": "recomendaria", "igual": false},
		}
	}
	return map[string]any{"orden": orden, "campos": campos}
}

func esquemaChecklist() map[string]any {
	return map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object",
		"properties": map[string]any{
			"verificacion_visual": map[string]any{"type": "boolean", "title": "Verificación visual"},
			"limpieza_completa":   map[string]any{"type": "boolean", "title": "Limpieza completa"},
			"observaciones":       map[string]any{"type": "string", "maxLength": 1000, "title": "Observaciones"},
		},
		"required": []any{"verificacion_visual", "limpieza_completa"},
	}
}

func esquemaUIChecklist() map[string]any {
	return map[string]any{
		"secciones": []any{
			map[string]any{"titulo": "Revisión", "campos": []any{"verificacion_visual", "limpieza_completa"}},
			map[string]any{"titulo": "Notas", "campos": []any{"observaciones"}},
		},
		"campos": map[string]any{
			"verificacion_visual": map[string]any{"widget": "casilla"},
			"limpieza_completa":   map[string]any{"widget": "casilla"},
			"observaciones":       map[string]any{"widget": "area_texto"},
		},
	}
}

func esquemaConsentimiento() map[string]any {
	return map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object",
		"properties": map[string]any{
			"acepta_terminos":   map[string]any{"type": "boolean", "const": true, "title": "Acepto los términos"},
			"autoriza_contacto": map[string]any{"type": "boolean", "title": "Autorizo que me contacten"},
			"fecha_aceptacion":  map[string]any{"type": "string", "format": "date", "title": "Fecha"},
		},
		"required": []any{"acepta_terminos", "fecha_aceptacion"},
	}
}

func esquemaUIConsentimiento() map[string]any {
	return map[string]any{
		"orden": []any{"acepta_terminos", "autoriza_contacto", "fecha_aceptacion"},
		"campos": map[string]any{
			"acepta_terminos":   map[string]any{"widget": "casilla"},
			"autoriza_contacto": map[string]any{"widget": "casilla"},
			"fecha_aceptacion":  map[string]any{"widget": "fecha"},
		},
	}
}

func esquemaFicha() map[string]any {
	return map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object",
		"properties": map[string]any{
			"nombre_completo": map[string]any{"type": "string", "minLength": 1, "maxLength": 120},
			"rut":             map[string]any{"type": "string", "format": "rut"},
		},
		"required": []any{"nombre_completo", "rut"},
	}
}
