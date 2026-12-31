package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/api"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/externos/usuariosroles"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/pruebajwt"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/store/memoria"
)

func TestSembrar(t *testing.T) {
	emisor := pruebajwt.Nuevo(t, "demo")
	jwks := httptest.NewServer(emisor)
	defer jwks.Close()
	token := emisor.Firmar(t, pruebajwt.Claims("e9bfeb73-45d0-45fe-9528-0a0f1959d855", "formularios:administrar"))
	router := api.NewRouter(api.RouterDeps{
		Metrics:      prometheus.NewRegistry(),
		Autenticador: api.NuevoAutenticadorJWKS(jwks.URL),
		Formularios:  service.NuevoServicioFormularios(memoria.NuevoRepositorioFormularios()),
	})
	for _, caso := range []struct {
		nombre, token      string
		estado, peticiones int
		fallo              string
	}{
		{"publicación", token, 200, 3, ""},
		{"sin token", "", 200, 0, "PT6"},
		{"PT6 sin modo dev", "", 404, 0, "HTTP 404"},
		{"publicación rechazada", token, 200, 3, "HTTP 409"},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			var salida bytes.Buffer
			solicitudes := make(chan string, 8)
			pt6 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "POST /api/dev/tokens", r.Method+" "+r.URL.Path)
				var pedido usuariosroles.SolicitudTokenPrueba
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&pedido))
				assert.Equal(t, &[]string{"formularios:administrar"}, pedido.PermisosExtra)
				solicitudes <- r.Header.Get("X-Request-Id")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(caso.estado)
				json.NewEncoder(w).Encode(usuariosroles.TokenPrueba{Token: caso.token})
			}))

			servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				solicitudes <- r.Header.Get("X-Request-Id")
				if caso.fallo != "" && strings.HasSuffix(r.URL.Path, "/publicar") {
					w.WriteHeader(409)
					return
				}
				router.ServeHTTP(w, r)
			}))

			err := sembrar(t.Context(), servidor.URL, pt6.URL, &salida)
			servidor.Close()
			pt6.Close()
			close(solicitudes)
			if caso.fallo == "" {
				require.NoError(t, err)
				assert.Contains(t, salida.String(), "estado=publicada")
			} else {
				require.ErrorContains(t, err, caso.fallo)
				assert.NotContains(t, salida.String(), "estado=publicada")
				assert.NotContains(t, err.Error(), token)
			}
			require.Len(t, solicitudes, caso.peticiones+1)
			primera := <-solicitudes
			assert.NotEmpty(t, primera)
			for id := range solicitudes {
				assert.Equal(t, primera, id)
			}
			assert.NotContains(t, salida.String(), token)
			if caso.peticiones == 3 {
				assert.Contains(t, salida.String(), "version_id=")
			}
		})
	}
}

func TestConfiguracionInvalida(t *testing.T) {
	for _, base := range []string{"", "ftp://localhost", "http://localhost/api", "http://usuario@localhost"} {
		require.ErrorContains(t, sembrar(t.Context(), base, "https://localhost", &bytes.Buffer{}), "INTEGRACION_API_URL")
	}
}
