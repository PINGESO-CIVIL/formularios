package e2e

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestE2EConsultaLentaSeCancela bloquea la tabla formularios, para que la consulta de la
// API quede esperando, y comprueba que se corta a los 5 s con 503, sin dejar la consulta
// viva en PostgreSQL ni afectar /readyz (MF-06).
func TestE2EConsultaLentaSeCancela(t *testing.T) {
	a := levantarAPI(t, "America/Santiago")
	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()

	tx, err := a.pool.Begin(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback(context.Background()) }()
	_, err = tx.Exec(ctx, "LOCK TABLE formularios IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)

	inicio := time.Now()
	r := a.pedir(http.MethodGet, "/api/formularios", "e2e-lenta", nil)
	duracion := time.Since(inicio)
	require.Equal(t, http.StatusServiceUnavailable, r.Estado, r.Cuerpo)
	assert.Contains(t, r.Tipo, "application/problem+json")
	assert.GreaterOrEqual(t, duracion, 4500*time.Millisecond)
	assert.Less(t, duracion, 8*time.Second)

	require.Equal(t, http.StatusOK, a.pedir(http.MethodGet, "/readyz", "", nil).Estado)
	require.Eventually(t, func() bool {
		var esperando int
		err := a.pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&esperando)
		return err == nil && esperando == 0
	}, 5*time.Second, 100*time.Millisecond, "la consulta cancelada sigue viva en PostgreSQL")

	require.NoError(t, tx.Rollback(ctx))
	require.Equal(t, http.StatusOK, a.pedir(http.MethodGet, "/api/formularios", "", nil).Estado)
}
