package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/repository"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
)

const (
	restriccionRespuestaUnica = "respuestas_unica_por_sujeto"
	estadoVersionPublicada    = string(service.EstadoVersionPublicada)
)

// RepositorioRespuestas implementa service.RepositorioRespuestas sobre PostgreSQL.
type RepositorioRespuestas struct {
	pool    *pgxpool.Pool
	q       *repository.Queries
	ahoraFn func() time.Time
}

var _ service.RepositorioRespuestas = (*RepositorioRespuestas)(nil)

// NuevoRepositorioRespuestas crea el repositorio persistente de respuestas.
func NuevoRepositorioRespuestas(pool *pgxpool.Pool) *RepositorioRespuestas {
	return &RepositorioRespuestas{
		pool:    pool,
		q:       repository.New(pool),
		ahoraFn: func() time.Time { return time.Now().UTC() },
	}
}

// Crear inserta un borrador tomando un candado compartido sobre el formulario (FOR SHARE)
// para evitar carreras con archivado (RN-FOR-05), verifica que la versión siga publicada,
// aplica el índice único parcial respuestas_unica_por_sujeto (RN-FOR-12) y escribe auditoría
// en la misma transacción (MF-29).
func (r *RepositorioRespuestas) Crear(ctx context.Context, resp service.Respuesta, _ bool, a service.Auditoria) (service.Respuesta, error) {
	datosJSON, err := codificarDatosRespuesta(resp.Datos)
	if err != nil {
		return service.Respuesta{}, err
	}

	err = enTransaccion(ctx, r.pool, func(q *repository.Queries) error {
		form, err := q.BloquearFormularioCompartido(ctx, resp.FormularioID)
		if sinFilas(err) {
			return service.ErrFormularioNoEncontrado
		}
		if err != nil {
			return fmt.Errorf("bloquear formulario para respuesta: %w", err)
		}
		if form.Estado == estadoFormularioArchivado {
			return service.ErrVersionNoPublicada
		}

		ver, err := q.ObtenerVersion(ctx, repository.ObtenerVersionParams{
			FormularioID: resp.FormularioID,
			ID:           resp.VersionID,
		})
		if sinFilas(err) {
			return service.ErrVersionNoEncontrada
		}
		if err != nil {
			return fmt.Errorf("verificar versión de respuesta: %w", err)
		}
		if ver.Estado != estadoVersionPublicada {
			return service.ErrVersionNoPublicada
		}

		if err := q.CrearRespuesta(ctx, repository.CrearRespuestaParams{
			ID:            resp.ID,
			FormularioID:  resp.FormularioID,
			VersionID:     resp.VersionID,
			SujetoTipo:    textoONulo(resp.SujetoTipo),
			SujetoID:      textoONulo(resp.SujetoID),
			Datos:         datosJSON,
			CreadoPor:     resp.CreadoPor,
			CreadoEn:      resp.CreadoEn,
			ActualizadoEn: resp.ActualizadoEn,
			Unica:         form.RespuestaUnica,
		}); err != nil {
			if violacionUnica(err, restriccionRespuestaUnica) {
				return service.ErrRespuestaUnicaDuplicada
			}
			return fmt.Errorf("crear respuesta: %w", err)
		}

		return registrarAuditoria(ctx, q, a, r.ahoraFn())
	})
	if err != nil {
		return service.Respuesta{}, err
	}

	return r.ObtenerPorID(ctx, resp.ID)
}

func (r *RepositorioRespuestas) ObtenerPorID(ctx context.Context, id string) (service.Respuesta, error) {
	fila, err := r.q.ObtenerRespuesta(ctx, id)
	if sinFilas(err) {
		return service.Respuesta{}, service.ErrNoEncontrada
	}
	if err != nil {
		return service.Respuesta{}, fmt.Errorf("obtener respuesta: %w", err)
	}
	return aRespuesta(fila)
}

// ActualizarBorrador reemplaza datos solo mientras la respuesta siga en borrador y el
// formulario continúe activo, registrando auditoría en la misma transacción.
func (r *RepositorioRespuestas) ActualizarBorrador(ctx context.Context, resp service.Respuesta, a service.Auditoria) (service.Respuesta, error) {
	datosJSON, err := codificarDatosRespuesta(resp.Datos)
	if err != nil {
		return service.Respuesta{}, err
	}

	err = enTransaccion(ctx, r.pool, func(q *repository.Queries) error {
		if err := verificarFormularioActivoCompartido(ctx, q, resp.FormularioID); err != nil {
			return err
		}
		filas, err := q.GuardarBorradorRespuesta(ctx, repository.GuardarBorradorRespuestaParams{
			Datos:         datosJSON,
			ActualizadoEn: resp.ActualizadoEn,
			ID:            resp.ID,
		})
		if err != nil {
			return fmt.Errorf("guardar borrador de respuesta: %w", err)
		}
		if filas == 0 {
			return motivoRespuestaNoActualizable(ctx, q, resp.ID)
		}
		return registrarAuditoria(ctx, q, a, r.ahoraFn())
	})
	if err != nil {
		return service.Respuesta{}, err
	}

	return r.ObtenerPorID(ctx, resp.ID)
}

// Enviar ejecuta la transición atómica borrador -> enviada mediante UPDATE ... WHERE estado = 'borrador'.
// Ante dos envíos concurrentes solo uno afecta una fila y escribe auditoría; el perdedor recibe ErrConflictoEstado (409).
func (r *RepositorioRespuestas) Enviar(ctx context.Context, resp service.Respuesta, a service.Auditoria) (service.Respuesta, error) {
	datosJSON, err := codificarDatosRespuesta(resp.Datos)
	if err != nil {
		return service.Respuesta{}, err
	}

	err = enTransaccion(ctx, r.pool, func(q *repository.Queries) error {
		if err := verificarFormularioActivoCompartido(ctx, q, resp.FormularioID); err != nil {
			return err
		}
		filas, err := q.EnviarRespuesta(ctx, repository.EnviarRespuestaParams{
			Datos:         datosJSON,
			HashContenido: textoONulo(resp.HashContenido),
			ActualizadoEn: resp.ActualizadoEn,
			EnviadaEn:     resp.EnviadaEn,
			ID:            resp.ID,
		})
		if err != nil {
			return fmt.Errorf("enviar respuesta: %w", err)
		}
		if filas == 0 {
			return motivoRespuestaNoActualizable(ctx, q, resp.ID)
		}
		return registrarAuditoria(ctx, q, a, r.ahoraFn())
	})
	if err != nil {
		return service.Respuesta{}, err
	}

	return r.ObtenerPorID(ctx, resp.ID)
}

func (r *RepositorioRespuestas) Listar(ctx context.Context, filtro service.FiltroRespuestas) ([]service.Respuesta, int, error) {
	formularioID := textoONulo(filtro.FormularioID)
	versionID := textoONulo(filtro.VersionID)
	estado := textoONulo(string(filtro.Estado))
	sujetoTipo := textoONulo(filtro.SujetoTipo)
	sujetoID := textoONulo(filtro.SujetoID)

	var creadoPor *string
	if !filtro.EsAdministrador && filtro.ActorID != "" {
		creadoPor = textoONulo(filtro.ActorID)
	}

	total, err := r.q.ContarRespuestas(ctx, repository.ContarRespuestasParams{
		FormularioID: formularioID,
		VersionID:    versionID,
		Estado:       estado,
		SujetoTipo:   sujetoTipo,
		SujetoID:     sujetoID,
		CreadoPor:    creadoPor,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("contar respuestas: %w", err)
	}

	filas, err := r.q.ListarRespuestas(ctx, repository.ListarRespuestasParams{
		FormularioID:   formularioID,
		VersionID:      versionID,
		Estado:         estado,
		SujetoTipo:     sujetoTipo,
		SujetoID:       sujetoID,
		CreadoPor:      creadoPor,
		Desplazamiento: int32(filtro.Desplazamiento),
		Limite:         int32(filtro.Limite),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("listar respuestas: %w", err)
	}

	respuestas := make([]service.Respuesta, 0, len(filas))
	for _, fila := range filas {
		item, err := aRespuesta(fila)
		if err != nil {
			return nil, 0, err
		}
		respuestas = append(respuestas, item)
	}
	return respuestas, int(total), nil
}

func verificarFormularioActivoCompartido(ctx context.Context, q *repository.Queries, formularioID string) error {
	form, err := q.BloquearFormularioCompartido(ctx, formularioID)
	if sinFilas(err) {
		return service.ErrFormularioNoEncontrado
	}
	if err != nil {
		return fmt.Errorf("verificar formulario activo: %w", err)
	}
	if form.Estado == estadoFormularioArchivado {
		return service.ErrVersionNoPublicada
	}
	return nil
}

func motivoRespuestaNoActualizable(ctx context.Context, q *repository.Queries, id string) error {
	if _, err := q.ObtenerRespuesta(ctx, id); sinFilas(err) {
		return service.ErrNoEncontrada
	} else if err != nil {
		return fmt.Errorf("verificar estado de respuesta: %w", err)
	}
	return service.ErrConflictoEstado
}

func codificarDatosRespuesta(datos map[string]any) ([]byte, error) {
	if datos == nil {
		datos = map[string]any{}
	}
	crudo, err := json.Marshal(datos)
	if err != nil {
		return nil, fmt.Errorf("codificar datos de respuesta: %w", err)
	}
	return crudo, nil
}

func aRespuesta(fila repository.Respuesta) (service.Respuesta, error) {
	var datos map[string]any
	if err := json.Unmarshal(fila.Datos, &datos); err != nil {
		return service.Respuesta{}, fmt.Errorf("leer datos de respuesta: %w", err)
	}
	if datos == nil {
		datos = map[string]any{}
	}

	resp := service.Respuesta{
		ID:            fila.ID,
		FormularioID:  fila.FormularioID,
		VersionID:     fila.VersionID,
		Estado:        service.EstadoRespuesta(fila.Estado),
		SujetoTipo:    textoONada(fila.SujetoTipo),
		SujetoID:      textoONada(fila.SujetoID),
		Datos:         datos,
		HashContenido: textoONada(fila.HashContenido),
		CreadoPor:     fila.CreadoPor,
		CreadoEn:      fila.CreadoEn.UTC(),
		ActualizadoEn: fila.ActualizadoEn.UTC(),
	}
	if fila.EnviadaEn != nil {
		enviada := fila.EnviadaEn.UTC()
		resp.EnviadaEn = &enviada
	}
	return resp, nil
}
