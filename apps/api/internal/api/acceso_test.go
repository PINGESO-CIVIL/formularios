package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/PINGESO-CIVIL/ms-formularios-pingeso/apps/api/internal/service"
)

const (
	subOperadorA     = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	subOperadorB     = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	subAdminResp     = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	subSinPermisos   = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	subSoloFormAdmin = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
)

// autenticadorPrueba simula el adaptador JWT RS256 de usuarios-roles (issue #7)
// usando el mismo extractor de token (Authorization: Bearer o cookie "sesion").
type autenticadorPrueba struct {
	tokens       map[string]Identidad
	indisponible bool
}

func (a *autenticadorPrueba) Autenticar(_ context.Context, r *http.Request) (Identidad, error) {
	if a.indisponible {
		return Identidad{}, ErrServicioIdentidadNoDisponible
	}
	token := ExtraerTokenPeticion(r)
	if token == "" {
		return Identidad{}, errors.New("token ausente: detalle interno que no debe filtrarse")
	}
	id, ok := a.tokens[token]
	if !ok {
		return Identidad{}, errors.New("firma inválida: detalle interno que no debe filtrarse")
	}
	return id, nil
}

func nuevoAutenticadorPrueba() *autenticadorPrueba {
	return &autenticadorPrueba{
		tokens: map[string]Identidad{
			"tok-operador-a": {UsuarioID: subOperadorA, Permisos: []string{permisoRespuestasOperar}},
			"tok-operador-b": {UsuarioID: subOperadorB, Permisos: []string{permisoRespuestasOperar}},
			"tok-admin-resp": {UsuarioID: subAdminResp, Permisos: []string{permisoRespuestasAdministrar}},
			"tok-sin-perm":   {UsuarioID: subSinPermisos, Permisos: nil},
			"tok-form-admin": {UsuarioID: subSoloFormAdmin, Permisos: []string{permisoFormulariosAdministrar}},
		},
	}
}

func hacerPeticionConCredencial(h http.Handler, metodo, ruta, bearer, cookie string, cuerpo any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if cuerpo != nil {
		_ = json.NewEncoder(&buf).Encode(cuerpo)
	}
	req := httptest.NewRequestWithContext(context.Background(), metodo, ruta, &buf)
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: nombreCookieSesion, Value: cookie})
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestExtraerTokenPeticion(t *testing.T) {
	assert.Empty(t, ExtraerTokenPeticion(nil))

	reqBearer := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/respuestas", nil)
	reqBearer.Header.Set("Authorization", "Bearer tok-header")
	reqBearer.AddCookie(&http.Cookie{Name: nombreCookieSesion, Value: "tok-cookie"})
	assert.Equal(t, "tok-header", ExtraerTokenPeticion(reqBearer), "Bearer tiene prioridad sobre cookie")

	reqMinuscula := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/respuestas", nil)
	reqMinuscula.Header.Set("Authorization", "bearer tok-minuscula")
	assert.Equal(t, "tok-minuscula", ExtraerTokenPeticion(reqMinuscula))

	reqCookie := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/respuestas", nil)
	reqCookie.AddCookie(&http.Cookie{Name: nombreCookieSesion, Value: "tok-cookie"})
	assert.Equal(t, "tok-cookie", ExtraerTokenPeticion(reqCookie))

	reqMalformado := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/respuestas", nil)
	reqMalformado.Header.Set("Authorization", "Basic dXNlcjpwYXNz")
	reqMalformado.AddCookie(&http.Cookie{Name: nombreCookieSesion, Value: "tok-cookie"})
	assert.Empty(t, ExtraerTokenPeticion(reqMalformado), "una cabecera Authorization inválida debe fallar cerrado")

	reqBearerVacio := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/respuestas", nil)
	reqBearerVacio.Header.Set("Authorization", "Bearer   ")
	assert.Empty(t, ExtraerTokenPeticion(reqBearerVacio))
}

// MF-04, MF-10, MF-12 y MF-41: matriz de acceso por permiso (nunca por nombre de rol).
func TestMatrizAccesoPorPermiso(t *testing.T) {
	auth := nuevoAutenticadorPrueba()
	repo := nuevoRepoPrueba()
	// Borrador propio del operador A para validar respuestas:operar en mutaciones.
	const idBorradorA = "30000000-0000-4000-8000-0000000000aa"
	repo.items[idBorradorA] = service.Respuesta{
		ID:           idBorradorA,
		FormularioID: uuidFormularioEncuesta,
		VersionID:    uuidVersionEncuesta,
		Estado:       service.EstadoBorrador,
		Datos:        map[string]any{"calificacion": 5},
		CreadoPor:    subOperadorA,
	}

	router := NewRouter(RouterDeps{
		Metrics:      prometheus.NewRegistry(),
		Autenticador: auth,
		Respuestas:   service.NuevoServicioRespuestasSimulado(repo),
	})

	// Endpoints de salud siguen siendo públicos sin token.
	for _, rutaPublica := range []string{"/healthz", "/readyz", "/metrics"} {
		rec := hacerPeticionConCredencial(router, http.MethodGet, rutaPublica, "", "", nil)
		assert.Equal(t, http.StatusOK, rec.Code, "endpoint público %s no debe exigir token", rutaPublica)
	}

	cuerpoIniciar := map[string]any{
		"formulario_id": uuidFormularioEncuesta,
		"version_id":    uuidVersionEncuesta,
		"datos":         map[string]any{"calificacion": 4},
	}
	cuerpoBorrador := map[string]any{"datos": map[string]any{"calificacion": 5}}

	casos := []struct {
		nombre   string
		metodo   string
		ruta     string
		cuerpo   any
		bearer   string
		cookie   string
		esperado int
	}{
		// Sin token o token inválido -> 401 (MF-10).
		{"iniciar sin token", http.MethodPost, "/api/respuestas", cuerpoIniciar, "", "", http.StatusUnauthorized},
		{"listar sin token", http.MethodGet, "/api/respuestas", nil, "", "", http.StatusUnauthorized},
		{"ver sin token", http.MethodGet, "/api/respuestas/" + idBorradorA, nil, "", "", http.StatusUnauthorized},
		{"guardar sin token", http.MethodPut, "/api/respuestas/" + idBorradorA, cuerpoBorrador, "", "", http.StatusUnauthorized},
		{"enviar sin token", http.MethodPost, "/api/respuestas/" + idBorradorA + "/enviar", map[string]any{}, "", "", http.StatusUnauthorized},
		{"token inválido", http.MethodGet, "/api/respuestas", nil, "tok-invalido", "", http.StatusUnauthorized},

		// Autenticado sin permisos o con permiso de otro recurso -> 403 (MF-12).
		{"iniciar sin permisos", http.MethodPost, "/api/respuestas", cuerpoIniciar, "tok-sin-perm", "", http.StatusForbidden},
		{"listar sin permisos", http.MethodGet, "/api/respuestas", nil, "tok-sin-perm", "", http.StatusForbidden},
		{"ver con formularios:administrar", http.MethodGet, "/api/respuestas/" + idBorradorA, nil, "tok-form-admin", "", http.StatusForbidden},
		{"guardar con formularios:administrar", http.MethodPut, "/api/respuestas/" + idBorradorA, cuerpoBorrador, "tok-form-admin", "", http.StatusForbidden},
		{"enviar con formularios:administrar", http.MethodPost, "/api/respuestas/" + idBorradorA + "/enviar", map[string]any{}, "tok-form-admin", "", http.StatusForbidden},
		{"crear formulario sin token", http.MethodPost, "/api/formularios", map[string]any{"nombre": "Prueba"}, "", "", http.StatusUnauthorized},
		{"crear formulario con respuestas:operar", http.MethodPost, "/api/formularios", map[string]any{"nombre": "Prueba"}, "tok-operador-a", "", http.StatusForbidden},

		// Solo respuestas:administrar -> puede leer (x-permiso-alternativo), no mutar.
		{"listar con respuestas:administrar", http.MethodGet, "/api/respuestas", nil, "tok-admin-resp", "", http.StatusOK},
		{"ver con respuestas:administrar", http.MethodGet, "/api/respuestas/" + idBorradorA, nil, "tok-admin-resp", "", http.StatusOK},
		{"iniciar con solo respuestas:administrar", http.MethodPost, "/api/respuestas", cuerpoIniciar, "tok-admin-resp", "", http.StatusForbidden},
		{"guardar con solo respuestas:administrar", http.MethodPut, "/api/respuestas/" + idBorradorA, cuerpoBorrador, "tok-admin-resp", "", http.StatusForbidden},
		{"enviar con solo respuestas:administrar", http.MethodPost, "/api/respuestas/" + idBorradorA + "/enviar", map[string]any{}, "tok-admin-resp", "", http.StatusForbidden},

		// Con respuestas:operar por Bearer y por cookie HttpOnly "sesion".
		{"iniciar con respuestas:operar", http.MethodPost, "/api/respuestas", cuerpoIniciar, "tok-operador-a", "", http.StatusCreated},
		{"listar por cookie sesion", http.MethodGet, "/api/respuestas", nil, "", "tok-operador-a", http.StatusOK},
		{"ver propia por cookie sesion", http.MethodGet, "/api/respuestas/" + idBorradorA, nil, "", "tok-operador-a", http.StatusOK},
		{"guardar propia con respuestas:operar", http.MethodPut, "/api/respuestas/" + idBorradorA, cuerpoBorrador, "tok-operador-a", "", http.StatusOK},
		{"enviar propia con respuestas:operar", http.MethodPost, "/api/respuestas/" + idBorradorA + "/enviar", map[string]any{}, "tok-operador-a", "", http.StatusOK},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			rec := hacerPeticionConCredencial(router, caso.metodo, caso.ruta, caso.bearer, caso.cookie, caso.cuerpo)
			assert.Equal(t, caso.esperado, rec.Code, rec.Body.String())
			if caso.esperado >= 400 {
				assert.Contains(t, rec.Header().Get("Content-Type"), tipoContenidoProblema)
				assert.NotContains(t, rec.Body.String(), "detalle interno")
			}
		})
	}

	// MF-04: si el verificador de identidad/JWKS falla, el middleware falla cerrado con 503 RFC 9457.
	auth.indisponible = true
	recCaido := hacerPeticionConCredencial(router, http.MethodGet, "/api/respuestas", "tok-operador-a", "", nil)
	assert.Equal(t, http.StatusServiceUnavailable, recCaido.Code)
	assert.Contains(t, recCaido.Header().Get("Content-Type"), tipoContenidoProblema)
}

// RN-FOR-09 / MF-14: el claim sub se asigna a creado_por y un usuario con respuestas:operar
// solo puede consultar, editar o enviar sus propias respuestas; respuestas:administrar ve todas.
func TestPropiedadRespuestasPorSub(t *testing.T) {
	auth := nuevoAutenticadorPrueba()
	router := NewRouter(RouterDeps{
		Metrics:      prometheus.NewRegistry(),
		Autenticador: auth,
		Respuestas:   service.NuevoServicioRespuestasSimulado(nuevoRepoPrueba()),
	})

	// 1. Operador A inicia una respuesta: creado_por debe quedar con subOperadorA (no ActorSimuladoDefecto).
	recCrearA := hacerPeticionConCredencial(router, http.MethodPost, "/api/respuestas", "tok-operador-a", "", map[string]any{
		"formulario_id": uuidFormularioEncuesta,
		"version_id":    uuidVersionEncuesta,
		"datos":         map[string]any{"calificacion": 5},
	})
	require.Equal(t, http.StatusCreated, recCrearA.Code)
	var respA RespuestaDTO
	require.NoError(t, json.Unmarshal(recCrearA.Body.Bytes(), &respA))
	assert.Equal(t, subOperadorA, respA.CreadoPor)
	assert.NotEqual(t, service.ActorSimuladoDefecto, respA.CreadoPor)

	// 2. Operador B inicia su propia respuesta.
	recCrearB := hacerPeticionConCredencial(router, http.MethodPost, "/api/respuestas", "tok-operador-b", "", map[string]any{
		"formulario_id": uuidFormularioChecklist,
		"version_id":    uuidVersionChecklist,
		"datos":         map[string]any{"verificacion_visual": true},
	})
	require.Equal(t, http.StatusCreated, recCrearB.Code)
	var respB RespuestaDTO
	require.NoError(t, json.Unmarshal(recCrearB.Body.Bytes(), &respB))
	assert.Equal(t, subOperadorB, respB.CreadoPor)

	// 3. Operador B no puede ver, editar ni enviar la respuesta de A -> 403 RFC 9457.
	for _, intento := range []struct {
		metodo string
		ruta   string
		cuerpo any
	}{
		{http.MethodGet, "/api/respuestas/" + respA.ID, nil},
		{http.MethodPut, "/api/respuestas/" + respA.ID, map[string]any{"datos": map[string]any{"calificacion": 1}}},
		{http.MethodPost, "/api/respuestas/" + respA.ID + "/enviar", map[string]any{}},
	} {
		rec := hacerPeticionConCredencial(router, intento.metodo, intento.ruta, "tok-operador-b", "", intento.cuerpo)
		assert.Equal(t, http.StatusForbidden, rec.Code, "%s %s debe rechazar acceso cruzado", intento.metodo, intento.ruta)
		assert.Contains(t, rec.Header().Get("Content-Type"), tipoContenidoProblema)
	}

	// 4. Operador A envía su respuesta; Operador B sigue recibiendo 403 (no filtra estado 409).
	recEnviarA := hacerPeticionConCredencial(router, http.MethodPost, "/api/respuestas/"+respA.ID+"/enviar", "tok-operador-a", "", map[string]any{})
	require.Equal(t, http.StatusOK, recEnviarA.Code)

	recBTrasEnvio := hacerPeticionConCredencial(router, http.MethodPut, "/api/respuestas/"+respA.ID, "tok-operador-b", "", map[string]any{
		"datos": map[string]any{"calificacion": 1},
	})
	assert.Equal(t, http.StatusForbidden, recBTrasEnvio.Code)

	// 5. Al listar, cada operador ve solo sus respuestas; respuestas:administrar ve todas.
	var listaA struct {
		Elementos []RespuestaDTO `json:"elementos"`
		Total     int            `json:"total"`
	}
	recListaA := hacerPeticionConCredencial(router, http.MethodGet, "/api/respuestas", "tok-operador-a", "", nil)
	require.Equal(t, http.StatusOK, recListaA.Code)
	require.NoError(t, json.Unmarshal(recListaA.Body.Bytes(), &listaA))
	assert.Equal(t, 1, listaA.Total)
	require.Len(t, listaA.Elementos, 1)
	assert.Equal(t, respA.ID, listaA.Elementos[0].ID)

	var listaAdmin struct {
		Elementos []RespuestaDTO `json:"elementos"`
		Total     int            `json:"total"`
	}
	recListaAdmin := hacerPeticionConCredencial(router, http.MethodGet, "/api/respuestas", "tok-admin-resp", "", nil)
	require.Equal(t, http.StatusOK, recListaAdmin.Code)
	require.NoError(t, json.Unmarshal(recListaAdmin.Body.Bytes(), &listaAdmin))
	assert.GreaterOrEqual(t, listaAdmin.Total, 2)
	assert.Contains(t, recListaAdmin.Body.String(), respA.ID)
	assert.Contains(t, recListaAdmin.Body.String(), respB.ID)

	recVerAdmin := hacerPeticionConCredencial(router, http.MethodGet, "/api/respuestas/"+respA.ID, "tok-admin-resp", "", nil)
	assert.Equal(t, http.StatusOK, recVerAdmin.Code)
}

// MF-40: los rechazos 401/403 quedan registrados en el log JSON sin filtrar tokens ni cookies.
func TestLogEnRechazosDeAccesoNoFiltraCredenciales(t *testing.T) {
	var salida bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&salida, nil)).With("servicio", "formularios", "version", "test")
	router := NewRouter(RouterDeps{
		Metrics:      prometheus.NewRegistry(),
		Logger:       logger,
		Autenticador: nuevoAutenticadorPrueba(),
		Respuestas:   service.NuevoServicioRespuestasSimulado(nuevoRepoPrueba()),
	})

	rec401 := hacerPeticionConCredencial(router, http.MethodGet, "/api/respuestas", "secreto-bearer-401", "secreto-cookie-401", nil)
	assert.Equal(t, http.StatusUnauthorized, rec401.Code)

	rec403 := hacerPeticionConCredencial(router, http.MethodGet, "/api/respuestas", "tok-sin-perm", "", nil)
	assert.Equal(t, http.StatusForbidden, rec403.Code)

	logs := salida.String()
	assert.Contains(t, logs, `"estado":401`)
	assert.Contains(t, logs, `"estado":403`)
	for _, secreto := range []string{"secreto-bearer-401", "secreto-cookie-401", "tok-sin-perm"} {
		assert.NotContains(t, logs, secreto)
	}
	assert.False(t, strings.Contains(logs, "Authorization"))
}
