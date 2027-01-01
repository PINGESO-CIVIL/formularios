//go:build integracion

package integracion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/externos/usuariosroles"
)

// El reporte omite identificadores, fechas, tokens y contenido de las respuestas.
type flujo struct {
	cliente         *http.Client
	base, solicitud string
	informe         strings.Builder
}

func (f *flujo) autenticar(t *testing.T, permiso string) string {
	t.Helper()
	pt6, err := usuariosroles.NewClientWithResponses(strings.TrimRight(os.Getenv("INTEGRACION_PT6_URL"), "/"), usuariosroles.WithHTTPClient(f.cliente))
	require.NoError(t, err)
	resp, err := pt6.EmitirTokenPruebaWithResponse(t.Context(), usuariosroles.SolicitudTokenPrueba{PermisosExtra: &[]string{permiso}}, func(_ context.Context, r *http.Request) error {
		r.Header.Set("X-Request-Id", f.solicitud)
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode(), "emisión en PT6")
	require.NotNil(t, resp.JSON200)
	require.NotEmpty(t, resp.JSON200.Token)
	fmt.Fprintf(&f.informe, "- PT6 emite JWT con %s (HTTP %d)\n", permiso, resp.StatusCode())
	return resp.JSON200.Token
}

type resultado struct {
	ID        uuid.UUID `json:"id"`
	VersionID uuid.UUID `json:"version_id"`
	Estado    string    `json:"estado"`
	Datos     struct {
		Comentario string `json:"comentario"`
	} `json:"datos"`
}

func (f *flujo) paso(t *testing.T, nombre, token, metodo, ruta, cuerpo string, esperado int) resultado {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), metodo, f.base+ruta, strings.NewReader(cuerpo))
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Request-Id", f.solicitud)
	if cuerpo != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := f.cliente.Do(req)
	require.NoError(t, err, nombre)
	defer resp.Body.Close()
	require.Equal(t, esperado, resp.StatusCode, nombre)
	require.Equal(t, f.solicitud, resp.Header.Get("X-Request-Id"), nombre)
	fmt.Fprintf(&f.informe, "- %s (HTTP %d)\n", nombre, resp.StatusCode)
	var dato resultado
	if esperado >= 400 {
		require.Contains(t, resp.Header.Get("Content-Type"), "application/problem+json")
		return dato
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&dato), nombre)
	require.NotEqual(t, uuid.Nil, dato.ID)
	return dato
}

// TestFlujoRespuestasPT6 cubre el tramo PT6 y Formularios sin depender de un consumidor.
func TestFlujoRespuestasPT6(t *testing.T) {
	for _, clave := range []string{"INTEGRACION_API_URL", "INTEGRACION_PT6_URL"} {
		require.NotEmpty(t, os.Getenv(clave), "falta %s", clave)
	}
	f := flujo{
		base:      strings.TrimRight(os.Getenv("INTEGRACION_API_URL"), "/"),
		solicitud: uuid.NewString(),
		cliente:   &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}
	t.Logf("request_id=%s", f.solicitud)
	f.informe.WriteString("# Integración de PT6 y Formularios\n\n")
	admin := f.autenticar(t, "formularios:administrar")
	operador := f.autenticar(t, "respuestas:operar")
	formulario := f.paso(t, "Crear encuesta", admin, "POST", "/api/formularios", fmt.Sprintf(`{"nombre":"Encuesta %s"}`, f.solicitud), 201)
	versiones := "/api/formularios/" + formulario.ID.String() + "/versiones"
	version := f.paso(t, "Crear versión", admin, "POST", versiones, `{"esquema":{"type":"object","properties":{"comentario":{"type":"string","minLength":1}},"required":["comentario"]}}`, 201)
	publicada := f.paso(t, "Publicar versión", admin, "POST", versiones+"/"+version.ID.String()+"/publicar", "", 200)
	require.Equal(t, version.ID, publicada.ID)
	require.Equal(t, "publicada", publicada.Estado)
	inicio := fmt.Sprintf(`{"formulario_id":"%s","version_id":"%s"}`, formulario.ID, version.ID)
	borrador := f.paso(t, "Iniciar respuesta", operador, "POST", "/api/respuestas", inicio, 201)
	ruta := "/api/respuestas/" + borrador.ID.String()
	f.paso(t, "Rechazar envío incompleto", operador, "POST", ruta+"/enviar", `{"datos":{}}`, 422)
	pendiente := f.paso(t, "Comprobar que sigue en borrador", operador, "GET", ruta, "", 200)
	require.Equal(t, borrador.ID, pendiente.ID)
	require.Equal(t, "borrador", pendiente.Estado)
	envio := f.paso(t, "Enviar respuesta completa", operador, "POST", ruta+"/enviar", `{"datos":{"comentario":"Inicial"}}`, 200)
	require.Equal(t, "enviada", envio.Estado)
	f.paso(t, "Rechazar modificación posterior", operador, "PUT", ruta, `{"datos":{"comentario":"Cambio"}}`, 409)
	final := f.paso(t, "Verificar respuesta original", operador, "GET", ruta, "", 200)
	require.Equal(t, borrador.ID, final.ID)
	require.Equal(t, version.ID, final.VersionID)
	require.Equal(t, "enviada", final.Estado)
	require.True(t, final.Datos.Comentario == "Inicial", "se alteró el contenido enviado")
	esperado, err := os.ReadFile("../testdata/integracion/flujo.golden.md")
	require.NoError(t, err)
	require.Equal(t, string(esperado), f.informe.String())
}
