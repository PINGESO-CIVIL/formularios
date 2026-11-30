package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestServidorExponeSalud(t *testing.T) {
	c := nuevoCliente(t)
	estado, _, _ := c.pedir(http.MethodGet, "/healthz", nil)
	require.Equal(t, http.StatusOK, estado)
}
