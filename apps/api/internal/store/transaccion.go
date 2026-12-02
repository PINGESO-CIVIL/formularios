package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/repository"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
)

// codigoViolacionUnica es el SQLSTATE de PostgreSQL para unique_violation.
const codigoViolacionUnica = "23505"

// enTransaccion ejecuta fn dentro de una transacción. Si fn devuelve error, o si falla el
// commit, se revierte todo: el cambio y su auditoría quedan juntos o no quedan (MF-29).
func enTransaccion(ctx context.Context, pool *pgxpool.Pool, fn func(q *repository.Queries) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("iniciar transacción: %w", err)
	}
	// Después de un commit exitoso el rollback no hace nada.
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	if err := fn(repository.New(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("confirmar transacción: %w", err)
	}
	return nil
}

// registrarAuditoria escribe quién, qué y cuándo en la tabla auditoria. Debe llamarse
// con las consultas de la misma transacción que el cambio.
func registrarAuditoria(ctx context.Context, q *repository.Queries, a service.Auditoria, ahora time.Time) error {
	var requestID *string
	if a.RequestID != "" {
		requestID = &a.RequestID
	}
	if err := q.RegistrarAuditoria(ctx, repository.RegistrarAuditoriaParams{
		ActorID:    a.ActorID,
		Accion:     a.Accion,
		Recurso:    a.Recurso,
		RecursoID:  a.RecursoID,
		RequestID:  requestID,
		OcurridoEn: ahora,
	}); err != nil {
		return fmt.Errorf("registrar auditoría: %w", err)
	}
	return nil
}

// violacionUnica indica si err es una violación de la restricción única indicada.
func violacionUnica(err error, restriccion string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == codigoViolacionUnica &&
		pgErr.ConstraintName == restriccion
}

// sinFilas indica si la consulta no encontró la fila buscada.
func sinFilas(err error) bool { return errors.Is(err, pgx.ErrNoRows) }
