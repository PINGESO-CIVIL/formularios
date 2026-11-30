package config

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// entornoValido devuelve un entorno completo; cada prueba pisa lo que necesita.
func entornoValido() map[string]string {
	return map[string]string{
		"API_PORT":      "8080",
		"API_ENV":       "dev",
		"DATABASE_URL":  "postgres://usuario:clave@localhost:5432/formularios?sslmode=disable",
		"AUTH_JWKS_URL": "http://usuarios-roles:8080/.well-known/jwks.json",
		"FRONTEND_URL":  "http://localhost:5140",
		"TZ":            "America/Santiago",
	}
}

func leerDe(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestCargarConEntornoCompleto(t *testing.T) {
	cfg, err := CargarDesde(leerDe(entornoValido()))
	require.NoError(t, err)

	assert.Equal(t, "8080", cfg.Puerto)
	assert.Equal(t, AmbienteDev, cfg.Ambiente)
	assert.True(t, cfg.PublicaDocs())
}

func TestEnProduccionNoSePublicanDocs(t *testing.T) {
	env := entornoValido()
	env["API_ENV"] = "prod"
	cfg, err := CargarDesde(leerDe(env))
	require.NoError(t, err)

	assert.False(t, cfg.PublicaDocs())
}

// MF-02: sin variables obligatorias el servicio no arranca y el error las nombra todas.
func TestCargarNombraTodasLasVariablesFaltantes(t *testing.T) {
	_, err := CargarDesde(leerDe(map[string]string{"API_PORT": "8080"}))
	require.Error(t, err)

	for _, nombre := range []string{"API_ENV", "DATABASE_URL", "AUTH_JWKS_URL", "FRONTEND_URL", "TZ"} {
		assert.Contains(t, err.Error(), nombre)
	}
	assert.NotContains(t, err.Error(), "API_PORT")
}

// MF-02: valores con formato inválido también impiden arrancar.
func TestCargarRechazaValoresInvalidos(t *testing.T) {
	casos := map[string]struct{ variable, valor string }{
		"puerto no numérico":     {"API_PORT", "ocho"},
		"puerto fuera de rango":  {"API_PORT", "70000"},
		"ambiente desconocido":   {"API_ENV", "staging"},
		"base sin esquema pg":    {"DATABASE_URL", "mysql://localhost/x"},
		"jwks sin esquema http":  {"AUTH_JWKS_URL", "usuarios-roles/jwks"},
		"frontend sin host":      {"FRONTEND_URL", "http://"},
		"zona horaria inválida":  {"TZ", "Marte/Olympus"},
		"variable solo espacios": {"API_ENV", "   "},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			env := entornoValido()
			env[c.variable] = c.valor
			_, err := CargarDesde(leerDe(env))
			require.Error(t, err)
			assert.True(t, strings.Contains(err.Error(), c.variable), "el error debe nombrar %s: %v", c.variable, err)
		})
	}
}

// El error nunca repite el valor recibido: DATABASE_URL puede traer la contraseña.
func TestErrorNoExponeLaContrasenaDeLaBase(t *testing.T) {
	env := entornoValido()
	env["DATABASE_URL"] = "mysql://usuario:clave-secreta@localhost/x"
	_, err := CargarDesde(leerDe(env))
	require.Error(t, err)

	assert.NotContains(t, err.Error(), "clave-secreta")
}
