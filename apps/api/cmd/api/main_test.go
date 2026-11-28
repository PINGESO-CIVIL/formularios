package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenAPIImprimeContrato31(t *testing.T) {
	var salida bytes.Buffer
	require.NoError(t, ejecutar(context.Background(), []string{"openapi"}, &salida))

	for _, esperado := range []string{"openapi: 3.1", "/healthz", "/readyz", "x-permiso"} {
		assert.Contains(t, salida.String(), esperado)
	}
}

func TestOpenAPIEscribeArchivo(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "openapi.yaml")
	require.NoError(t, ejecutar(context.Background(), []string{"openapi", ruta}, nil))

	contenido, err := os.ReadFile(ruta)
	require.NoError(t, err)
	assert.Contains(t, string(contenido), "openapi: 3.1")
}

// MF-02: sin configuración el servidor no arranca.
func TestNoArrancaSinConfiguracion(t *testing.T) {
	for _, v := range []string{"API_PORT", "API_ENV", "DATABASE_URL", "AUTH_JWKS_URL", "FRONTEND_URL", "TZ"} {
		t.Setenv(v, "")
	}
	err := ejecutar(context.Background(), nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "DATABASE_URL")
}
