package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestServidorExponeSalud(t *testing.T) {
	c := nuevoCliente(t)
	c.token = ""
	estado, _, _ := c.pedir(http.MethodGet, "/healthz", nil)
	require.Equal(t, http.StatusOK, estado)
}

func TestServidorProtegeFormularios(t *testing.T) {
	c := nuevoCliente(t)
	c.token = ""
	estado, tipo, _ := c.pedir(http.MethodGet, "/api/formularios", nil)
	require.Equal(t, http.StatusUnauthorized, estado)
	require.Contains(t, tipo, "application/problem+json")
}
