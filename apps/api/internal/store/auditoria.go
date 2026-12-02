package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/repository"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
)

// RepositorioAuditoria implementa service.RepositorioAuditoria (solo lectura) sobre
// PostgreSQL. La escritura la hace cada repositorio con registrarAuditoria, dentro de la
// transacción de su cambio.
type RepositorioAuditoria struct {
	q *repository.Queries
}

var _ service.RepositorioAuditoria = (*RepositorioAuditoria)(nil)

// NuevoRepositorioAuditoria crea el repositorio de consulta de auditoría.
func NuevoRepositorioAuditoria(pool *pgxpool.Pool) *RepositorioAuditoria {
	return &RepositorioAuditoria{q: repository.New(pool)}
}

func (r *RepositorioAuditoria) ListarAuditoria(ctx context.Context, filtro service.FiltroAuditoria) ([]service.RegistroAuditoria, int, error) {
	recurso, recursoID := textoONulo(filtro.Recurso), textoONulo(filtro.RecursoID)
	actorID, accion := textoONulo(filtro.ActorID), textoONulo(filtro.Accion)

	total, err := r.q.ContarAuditoria(ctx, repository.ContarAuditoriaParams{
		Recurso: recurso, RecursoID: recursoID, ActorID: actorID, Accion: accion,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("contar auditoría: %w", err)
	}
	filas, err := r.q.ListarAuditoria(ctx, repository.ListarAuditoriaParams{
		Recurso: recurso, RecursoID: recursoID, ActorID: actorID, Accion: accion,
		Limite: int32(filtro.Limite), Desplazamiento: int32(filtro.Desplazamiento),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("listar auditoría: %w", err)
	}
	registros := make([]service.RegistroAuditoria, 0, len(filas))
	for _, f := range filas {
		registros = append(registros, service.RegistroAuditoria{
			ActorID:    f.ActorID,
			Accion:     f.Accion,
			Recurso:    f.Recurso,
			RecursoID:  f.RecursoID,
			RequestID:  textoONada(f.RequestID),
			OcurridoEn: f.OcurridoEn.UTC(),
		})
	}
	return registros, int(total), nil
}
