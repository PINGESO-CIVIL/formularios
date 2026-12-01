package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/repository"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
)

// Nombres de las restricciones de las migraciones que el store traduce a errores del
// service.
const (
	restriccionCodigoUnico    = "formularios_codigo_unico"
	restriccionUnBorrador     = "versiones_formulario_un_borrador"
	restriccionNumeroUnico    = "versiones_formulario_numero_unico"
	estadoFormularioArchivado = string(service.EstadoFormularioArchivado)
)

// RepositorioFormularios implementa service.RepositorioFormularios sobre PostgreSQL.
type RepositorioFormularios struct {
	pool    *pgxpool.Pool
	q       *repository.Queries
	ahoraFn func() time.Time
}

var _ service.RepositorioFormularios = (*RepositorioFormularios)(nil)

// NuevoRepositorioFormularios crea el repositorio de formularios y versiones.
func NuevoRepositorioFormularios(pool *pgxpool.Pool) *RepositorioFormularios {
	return &RepositorioFormularios{
		pool:    pool,
		q:       repository.New(pool),
		ahoraFn: func() time.Time { return time.Now().UTC() },
	}
}

func (r *RepositorioFormularios) CrearFormulario(ctx context.Context, f service.Formulario, a service.Auditoria) (service.Formulario, error) {
	err := enTransaccion(ctx, r.pool, func(q *repository.Queries) error {
		if err := q.CrearFormulario(ctx, repository.CrearFormularioParams{
			ID:             f.ID,
			Codigo:         textoONulo(f.Codigo),
			Nombre:         f.Nombre,
			Descripcion:    f.Descripcion,
			Categoria:      f.Categoria,
			Etiquetas:      etiquetasNoNulas(f.Etiquetas),
			Estado:         string(f.Estado),
			RespuestaUnica: f.RespuestaUnica,
			CreadoPor:      f.CreadoPor,
			CreadoEn:       f.CreadoEn,
			ActualizadoEn:  f.ActualizadoEn,
		}); err != nil {
			if violacionUnica(err, restriccionCodigoUnico) {
				return service.ErrCodigoDuplicado
			}
			return fmt.Errorf("crear formulario: %w", err)
		}
		return registrarAuditoria(ctx, q, a, r.ahoraFn())
	})
	if err != nil {
		return service.Formulario{}, err
	}
	f.Etiquetas = etiquetasNoNulas(f.Etiquetas)
	f.VersionVigente = nil
	return f, nil
}

func (r *RepositorioFormularios) ObtenerFormulario(ctx context.Context, id string) (service.Formulario, error) {
	fila, err := r.q.ObtenerFormulario(ctx, id)
	if sinFilas(err) {
		return service.Formulario{}, service.ErrFormularioNoEncontrado
	}
	if err != nil {
		return service.Formulario{}, fmt.Errorf("obtener formulario: %w", err)
	}
	formularios := []service.Formulario{aFormulario(repository.ListarFormulariosRow(fila))}
	if err := r.completarVigentes(ctx, formularios); err != nil {
		return service.Formulario{}, err
	}
	return formularios[0], nil
}

// ActualizarFormulario modifica metadatos o archiva. La guarda estado = 'activo' del
// UPDATE impide cambiar un formulario archivado aunque otra petición lo archive al mismo
// tiempo. El código no se modifica.
func (r *RepositorioFormularios) ActualizarFormulario(ctx context.Context, f service.Formulario, a service.Auditoria) (service.Formulario, error) {
	err := enTransaccion(ctx, r.pool, func(q *repository.Queries) error {
		filas, err := q.ActualizarFormularioActivo(ctx, repository.ActualizarFormularioActivoParams{
			Nombre:         f.Nombre,
			Descripcion:    f.Descripcion,
			Categoria:      f.Categoria,
			Etiquetas:      etiquetasNoNulas(f.Etiquetas),
			Estado:         string(f.Estado),
			RespuestaUnica: f.RespuestaUnica,
			ActualizadoEn:  f.ActualizadoEn,
			ID:             f.ID,
		})
		if err != nil {
			return fmt.Errorf("actualizar formulario: %w", err)
		}
		if filas == 0 {
			return r.motivoFormularioNoActualizable(ctx, q, f.ID)
		}
		return registrarAuditoria(ctx, q, a, r.ahoraFn())
	})
	if err != nil {
		return service.Formulario{}, err
	}
	return r.ObtenerFormulario(ctx, f.ID)
}

func (r *RepositorioFormularios) ListarFormularios(ctx context.Context, filtro service.FiltroFormularios) ([]service.Formulario, int, error) {
	estado := textoONulo(string(filtro.Estado))
	categoria := textoONulo(filtro.Categoria)
	codigo := textoONulo(filtro.Codigo)
	patron := patronBusqueda(filtro.Busqueda)

	total, err := r.q.ContarFormularios(ctx, repository.ContarFormulariosParams{
		Estado: estado, Categoria: categoria, Codigo: codigo, Patron: patron,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("contar formularios: %w", err)
	}
	filas, err := r.q.ListarFormularios(ctx, repository.ListarFormulariosParams{
		Estado: estado, Categoria: categoria, Codigo: codigo, Patron: patron,
		Limite: int32(filtro.Limite), Desplazamiento: int32(filtro.Desplazamiento),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("listar formularios: %w", err)
	}
	formularios := make([]service.Formulario, 0, len(filas))
	for _, fila := range filas {
		formularios = append(formularios, aFormulario(fila))
	}
	if err := r.completarVigentes(ctx, formularios); err != nil {
		return nil, 0, err
	}
	return formularios, int(total), nil
}

// CrearVersion toma el candado de fila del formulario, así dos creaciones simultáneas se
// serializan: el número se calcula dentro de la transacción (RN-FOR-03) y la segunda
// choca con el índice único de borrador (RN-FOR-02).
func (r *RepositorioFormularios) CrearVersion(ctx context.Context, v service.Version, a service.Auditoria) (service.Version, error) {
	esquema, esquemaUI, err := codificarEsquemas(v)
	if err != nil {
		return service.Version{}, err
	}
	err = enTransaccion(ctx, r.pool, func(q *repository.Queries) error {
		if err := bloquearFormularioActivo(ctx, q, v.FormularioID); err != nil {
			return err
		}
		numero, err := q.SiguienteNumeroVersion(ctx, v.FormularioID)
		if err != nil {
			return fmt.Errorf("calcular número de versión: %w", err)
		}
		v.Numero = int(numero)
		if err := q.CrearVersion(ctx, repository.CrearVersionParams{
			ID:           v.ID,
			FormularioID: v.FormularioID,
			Numero:       numero,
			Esquema:      esquema,
			EsquemaUi:    esquemaUI,
			Notas:        v.Notas,
			CreadoPor:    v.CreadoPor,
			CreadoEn:     v.CreadoEn,
		}); err != nil {
			switch {
			case violacionUnica(err, restriccionUnBorrador):
				return service.ErrBorradorExistente
			case violacionUnica(err, restriccionNumeroUnico):
				return service.ErrNumeroVersionDuplicado
			}
			return fmt.Errorf("crear versión: %w", err)
		}
		return registrarAuditoria(ctx, q, a, r.ahoraFn())
	})
	if err != nil {
		return service.Version{}, err
	}
	v.Estado = service.EstadoVersionBorrador
	return v, nil
}

func (r *RepositorioFormularios) ObtenerVersion(ctx context.Context, formularioID, versionID string) (service.Version, error) {
	fila, err := r.q.ObtenerVersion(ctx, repository.ObtenerVersionParams{FormularioID: formularioID, ID: versionID})
	if sinFilas(err) {
		return service.Version{}, service.ErrVersionNoEncontrada
	}
	if err != nil {
		return service.Version{}, fmt.Errorf("obtener versión: %w", err)
	}
	return aVersion(fila)
}

// ActualizarVersion edita o publica un borrador. La guarda estado = 'borrador' del UPDATE
// hace que solo una de varias publicaciones simultáneas tenga efecto (RN-FOR-01).
func (r *RepositorioFormularios) ActualizarVersion(ctx context.Context, v service.Version, a service.Auditoria) (service.Version, error) {
	esquema, esquemaUI, err := codificarEsquemas(v)
	if err != nil {
		return service.Version{}, err
	}
	err = enTransaccion(ctx, r.pool, func(q *repository.Queries) error {
		if err := bloquearFormularioActivo(ctx, q, v.FormularioID); err != nil {
			return err
		}
		filas, err := q.ActualizarBorrador(ctx, repository.ActualizarBorradorParams{
			Esquema:      esquema,
			EsquemaUi:    esquemaUI,
			Notas:        v.Notas,
			Estado:       string(v.Estado),
			PublicadaPor: textoONulo(v.PublicadaPor),
			PublicadaEn:  v.PublicadaEn,
			FormularioID: v.FormularioID,
			ID:           v.ID,
		})
		if err != nil {
			return fmt.Errorf("actualizar versión: %w", err)
		}
		if filas == 0 {
			if _, err := q.ObtenerVersion(ctx, repository.ObtenerVersionParams{
				FormularioID: v.FormularioID, ID: v.ID,
			}); sinFilas(err) {
				return service.ErrVersionNoEncontrada
			} else if err != nil {
				return fmt.Errorf("obtener versión: %w", err)
			}
			return service.ErrVersionInmutable
		}
		return registrarAuditoria(ctx, q, a, r.ahoraFn())
	})
	if err != nil {
		return service.Version{}, err
	}
	return r.ObtenerVersion(ctx, v.FormularioID, v.ID)
}

func (r *RepositorioFormularios) ListarVersiones(ctx context.Context, filtro service.FiltroVersiones) ([]service.Version, int, error) {
	estado := textoONulo(string(filtro.Estado))
	total, err := r.q.ContarVersiones(ctx, repository.ContarVersionesParams{
		FormularioID: filtro.FormularioID, Estado: estado,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("contar versiones: %w", err)
	}
	filas, err := r.q.ListarVersiones(ctx, repository.ListarVersionesParams{
		FormularioID: filtro.FormularioID, Estado: estado,
		Limite: int32(filtro.Limite), Desplazamiento: int32(filtro.Desplazamiento),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("listar versiones: %w", err)
	}
	versiones := make([]service.Version, 0, len(filas))
	for _, fila := range filas {
		v, err := aVersion(fila)
		if err != nil {
			return nil, 0, err
		}
		versiones = append(versiones, v)
	}
	return versiones, int(total), nil
}

// SiguienteNumero es solo informativo: CrearVersion vuelve a calcular el número dentro de
// su transacción, con el formulario bloqueado.
func (r *RepositorioFormularios) SiguienteNumero(ctx context.Context, formularioID string) (int, error) {
	numero, err := r.q.SiguienteNumeroVersion(ctx, formularioID)
	if err != nil {
		return 0, fmt.Errorf("calcular número de versión: %w", err)
	}
	return int(numero), nil
}

func (r *RepositorioFormularios) UltimaVersion(ctx context.Context, formularioID string) (service.Version, error) {
	fila, err := r.q.UltimaVersion(ctx, formularioID)
	if sinFilas(err) {
		return service.Version{}, service.ErrVersionNoEncontrada
	}
	if err != nil {
		return service.Version{}, fmt.Errorf("obtener última versión: %w", err)
	}
	return aVersion(fila)
}

// completarVigentes agrega a cada formulario su última versión publicada.
func (r *RepositorioFormularios) completarVigentes(ctx context.Context, formularios []service.Formulario) error {
	if len(formularios) == 0 {
		return nil
	}
	ids := make([]string, len(formularios))
	for i, f := range formularios {
		ids[i] = f.ID
	}
	vigentes, err := r.q.VersionesVigentes(ctx, ids)
	if err != nil {
		return fmt.Errorf("obtener versiones vigentes: %w", err)
	}
	porFormulario := make(map[string]service.ResumenVersion, len(vigentes))
	for _, v := range vigentes {
		if v.PublicadaEn == nil {
			continue // el CHECK de publicación completa lo impide; se ignora por seguridad
		}
		porFormulario[v.FormularioID] = service.ResumenVersion{
			ID: v.ID, Numero: int(v.Numero), PublicadaEn: v.PublicadaEn.UTC(),
		}
	}
	for i := range formularios {
		if v, ok := porFormulario[formularios[i].ID]; ok {
			formularios[i].VersionVigente = &v
		}
	}
	return nil
}

// motivoFormularioNoActualizable explica por qué un UPDATE ... WHERE estado = 'activo' no
// afectó filas.
func (r *RepositorioFormularios) motivoFormularioNoActualizable(ctx context.Context, q *repository.Queries, id string) error {
	if _, err := q.ObtenerFormulario(ctx, id); sinFilas(err) {
		return service.ErrFormularioNoEncontrado
	} else if err != nil {
		return fmt.Errorf("obtener formulario: %w", err)
	}
	return service.ErrFormularioArchivado
}

// bloquearFormularioActivo toma el candado de fila del formulario y exige que esté activo.
func bloquearFormularioActivo(ctx context.Context, q *repository.Queries, id string) error {
	estado, err := q.BloquearFormulario(ctx, id)
	if sinFilas(err) {
		return service.ErrFormularioNoEncontrado
	}
	if err != nil {
		return fmt.Errorf("bloquear formulario: %w", err)
	}
	if estado == estadoFormularioArchivado {
		return service.ErrFormularioArchivado
	}
	return nil
}

func aFormulario(f repository.ListarFormulariosRow) service.Formulario {
	return service.Formulario{
		ID:             f.ID,
		Codigo:         textoONada(f.Codigo),
		Nombre:         f.Nombre,
		Descripcion:    f.Descripcion,
		Categoria:      f.Categoria,
		Etiquetas:      etiquetasNoNulas(f.Etiquetas),
		Estado:         service.EstadoFormulario(f.Estado),
		RespuestaUnica: f.RespuestaUnica,
		CreadoPor:      f.CreadoPor,
		CreadoEn:       f.CreadoEn.UTC(),
		ActualizadoEn:  f.ActualizadoEn.UTC(),
	}
}

func aVersion(v repository.VersionesFormulario) (service.Version, error) {
	version := service.Version{
		ID:           v.ID,
		FormularioID: v.FormularioID,
		Numero:       int(v.Numero),
		Estado:       service.EstadoVersion(v.Estado),
		Notas:        v.Notas,
		CreadoPor:    v.CreadoPor,
		CreadoEn:     v.CreadoEn.UTC(),
		PublicadaPor: textoONada(v.PublicadaPor),
	}
	if v.PublicadaEn != nil {
		publicada := v.PublicadaEn.UTC()
		version.PublicadaEn = &publicada
	}
	if err := json.Unmarshal(v.Esquema, &version.Esquema); err != nil {
		return service.Version{}, fmt.Errorf("leer esquema de la versión: %w", err)
	}
	if err := json.Unmarshal(v.EsquemaUi, &version.EsquemaUI); err != nil {
		return service.Version{}, fmt.Errorf("leer esquema_ui de la versión: %w", err)
	}
	if version.EsquemaUI == nil {
		version.EsquemaUI = map[string]any{}
	}
	return version, nil
}

func codificarEsquemas(v service.Version) (esquema, esquemaUI []byte, err error) {
	if esquema, err = json.Marshal(v.Esquema); err != nil {
		return nil, nil, fmt.Errorf("codificar esquema: %w", err)
	}
	ui := v.EsquemaUI
	if ui == nil {
		ui = map[string]any{}
	}
	if esquemaUI, err = json.Marshal(ui); err != nil {
		return nil, nil, fmt.Errorf("codificar esquema_ui: %w", err)
	}
	return esquema, esquemaUI, nil
}

// patronBusqueda arma el patrón de ILIKE para buscar texto en el nombre, escapando los
// comodines para que "100%" busque literalmente "100%".
func patronBusqueda(busqueda string) *string {
	busqueda = strings.TrimSpace(busqueda)
	if busqueda == "" {
		return nil
	}
	escapado := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(busqueda)
	patron := "%" + escapado + "%"
	return &patron
}

func textoONulo(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func textoONada(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func etiquetasNoNulas(etiquetas []string) []string {
	if etiquetas == nil {
		return []string{}
	}
	return etiquetas
}
