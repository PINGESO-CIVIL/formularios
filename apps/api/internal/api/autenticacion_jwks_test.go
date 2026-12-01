package api

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/pruebajwt"
)

func TestJWTRechazaCredencialesInvalidas(t *testing.T) {
	emisor := pruebajwt.Nuevo(t, "pt6")
	jwks := httptest.NewServer(emisor)
	t.Cleanup(jwks.Close)
	router := NewRouter(RouterDeps{
		Metrics:      prometheus.NewRegistry(),
		Autenticador: NuevoAutenticadorJWKS(jwks.URL),
	})

	casos := []struct {
		nombre string
		editar func(jwt.MapClaims)
	}{
		{"expirado", func(c jwt.MapClaims) { c["exp"] = time.Now().Add(-time.Minute).Unix() }},
		{"sin expiración", func(c jwt.MapClaims) { delete(c, "exp") }},
		{"todavía no vigente", func(c jwt.MapClaims) { c["nbf"] = time.Now().Add(time.Minute).Unix() }},
		{"emisor incorrecto", func(c jwt.MapClaims) { c["iss"] = "otro-emisor" }},
		{"audiencia incorrecta", func(c jwt.MapClaims) { c["aud"] = []string{"otro-servicio"} }},
		{"sin sujeto", func(c jwt.MapClaims) { delete(c, "sub") }},
		{"sujeto que no es UUID", func(c jwt.MapClaims) { c["sub"] = "usuario" }},
		{"permisos que no son un arreglo", func(c jwt.MapClaims) { c["permisos"] = permisoRespuestasOperar }},
	}
	rechazar := func(t *testing.T, token string) {
		t.Helper()
		rec := hacerPeticionConCredencial(router, http.MethodGet, "/api/formularios", token, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Header().Get("Content-Type"), tipoContenidoProblema)
		assert.NotContains(t, rec.Body.String(), token)
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			claims := pruebajwt.Claims(subOperadorA)
			caso.editar(claims)
			rechazar(t, emisor.Firmar(t, claims))
		})
	}
	t.Run("firma de otro emisor", func(t *testing.T) {
		ajeno := pruebajwt.Nuevo(t, "pt6")
		rechazar(t, ajeno.Firmar(t, pruebajwt.Claims(subOperadorA)))
	})
	t.Run("kid desconocido", func(t *testing.T) {
		ajeno := pruebajwt.Nuevo(t, "otro-kid")
		rechazar(t, ajeno.Firmar(t, pruebajwt.Claims(subOperadorA)))
	})
	t.Run("algoritmo distinto de RS256", func(t *testing.T) {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, pruebajwt.Claims(subOperadorA))
		token.Header["kid"] = "pt6"
		firmado, err := token.SignedString([]byte("llave-efimera-de-prueba"))
		require.NoError(t, err)
		rechazar(t, firmado)
	})
}

func TestJWKSReemplazaLlavesCuandoRotan(t *testing.T) {
	original := pruebajwt.Nuevo(t, "original")
	nuevo := pruebajwt.Nuevo(t, "nuevo")
	var activo atomic.Pointer[pruebajwt.Emisor]
	activo.Store(original)
	var consultas atomic.Int32
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		consultas.Add(1)
		activo.Load().ServeHTTP(w, r)
	}))
	t.Cleanup(jwks.Close)
	auth := NuevoAutenticadorJWKS(jwks.URL).(*autenticadorJWKS)
	router := NewRouter(RouterDeps{Metrics: prometheus.NewRegistry(), Autenticador: auth})
	tokenOriginal := original.Firmar(t, pruebajwt.Claims(subOperadorA))
	tokenNuevo := nuevo.Firmar(t, pruebajwt.Claims(subOperadorA))

	pedir := func(token string) *httptest.ResponseRecorder {
		return hacerPeticionConCredencial(router, http.MethodGet, "/api/formularios", token, "", nil)
	}
	require.Contains(t, pedir(tokenOriginal).Body.String(), "servicio de formularios")
	require.Contains(t, pedir(tokenOriginal).Body.String(), "servicio de formularios")
	require.EqualValues(t, 1, consultas.Load())

	activo.Store(nuevo)
	auth.reintentar = time.Time{}
	require.Contains(t, pedir(tokenNuevo).Body.String(), "servicio de formularios")
	require.EqualValues(t, 2, consultas.Load())
	require.Equal(t, http.StatusUnauthorized, pedir(tokenOriginal).Code)

	jwks.Close()
	auth.vencen = time.Time{}
	auth.reintentar = time.Time{}
	rec := pedir(tokenNuevo)
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
	assert.Contains(t, rec.Body.String(), "servicio de identidad")
	assert.NotContains(t, rec.Body.String(), jwks.URL)
}

func TestJWKSIndisponibleRespetaTimeout(t *testing.T) {
	emisor := pruebajwt.Nuevo(t, "lento")
	var consultas atomic.Int32
	jwks := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		consultas.Add(1)
		select {
		case <-r.Context().Done():
		case <-time.After(8 * time.Second):
		}
	}))
	t.Cleanup(jwks.Close)
	router := NewRouter(RouterDeps{
		Metrics:      prometheus.NewRegistry(),
		Autenticador: NuevoAutenticadorJWKS(jwks.URL),
	})
	token := emisor.Firmar(t, pruebajwt.Claims(subOperadorA))

	salud := hacerPeticionConCredencial(router, http.MethodGet, "/healthz", "", "", nil)
	require.Equal(t, http.StatusOK, salud.Code)
	require.Zero(t, consultas.Load())

	inicio := time.Now()
	rec := hacerPeticionConCredencial(router, http.MethodGet, "/api/formularios", token, "", nil)
	duracion := time.Since(inicio)
	require.Equal(t, http.StatusServiceUnavailable, rec.Code)
	assert.GreaterOrEqual(t, duracion, 4500*time.Millisecond)
	assert.Less(t, duracion, 7*time.Second)
	assert.Contains(t, rec.Header().Get("Content-Type"), tipoContenidoProblema)
	assert.Contains(t, rec.Body.String(), "servicio de identidad")
	assert.NotContains(t, rec.Body.String(), jwks.URL)
	assert.NotContains(t, rec.Body.String(), token)
	assert.EqualValues(t, 1, consultas.Load())
}
