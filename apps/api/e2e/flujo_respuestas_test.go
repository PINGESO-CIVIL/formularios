package e2e

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	subOperadorAE2E   = "a1111111-1111-4111-8111-111111111111"
	subOperadorBE2E   = "b2222222-2222-4222-8222-222222222222"
	subAdminRespE2E   = "c3333333-3333-4333-8333-333333333333"
	centinelaDatosE2E = "secreto-contenido-respuesta-e2e-98765"
)

// TestE2EFlujoRespuestas verifica el ciclo de vida real de respuestas contra el binario
// compilado de cmd/api y PostgreSQL real en tres zonas horarias (issue #11, DAS §9):
// cero datos simulados, RN-FOR-04, 05, 06, 07, 09, 10 y 12 (MF-14, 24 a 27, 29, 33, 40).
func TestE2EFlujoRespuestas(t *testing.T) {
	for _, zona := range zonasE2E {
		t.Run(strings.ReplaceAll(zona, "/", "_"), func(t *testing.T) {
			a := levantarAPI(t, zona)
			rep := verificarFlujoRespuestas(t, a)
			compararConGolden(t, "flujo_respuestas", rep.String())
		})
	}
}

// verificarFlujoRespuestas recorre el escenario con aserciones por paso y además lo
// registra en un reporte determinista (sin UUID ni fechas) que se compara con el golden.
func verificarFlujoRespuestas(t *testing.T, a *apiReal) *reporte {
	t.Helper()
	r := nuevoReporte("E2E: respuestas contra PostgreSQL real")

	tokForm := a.token
	tokOpA := a.firmar(subOperadorAE2E, "respuestas:operar")
	tokOpB := a.firmar(subOperadorBE2E, "respuestas:operar")
	tokAdminResp := a.firmar(subAdminRespE2E, "respuestas:administrar")

	exigir := func(res respuestaHTTP, estado int) {
		t.Helper()
		require.Equal(t, estado, res.Estado, "%v", res.Cuerpo)
		if estado >= 400 {
			require.Contains(t, res.Tipo, "application/problem+json")
		}
	}

	// 1. Criterio de aceptación #11: base limpia sin datos simulados en /api/respuestas.
	res := a.pedirConToken(tokAdminResp, http.MethodGet, "/api/respuestas", "resp-e2e-01", nil)
	exigir(res, http.StatusOK)
	assert.EqualValues(t, 0, res.Cuerpo["total"], "ningún endpoint de respuestas debe devolver datos simulados")
	r.paso("Sin datos simulados (respuestas:administrar ve todo)", "GET", "/api/respuestas", res.Estado, fmt.Sprintf("total=%v", res.Cuerpo["total"]))

	// 2. Crear formulario con respuesta_unica=true y publicar v1 con esquema 2020-12 (incluye rut).
	res = a.pedirConToken(tokForm, http.MethodPost, "/api/formularios", "resp-e2e-02", map[string]any{
		"codigo":          "ficha-e2e",
		"nombre":          "Ficha E2E Respuestas",
		"categoria":       "ficha",
		"respuesta_unica": true,
	})
	exigir(res, http.StatusCreated)
	formID := texto(res, "id")
	r.nombrar(formID, "F")
	r.paso("Crear formulario de respuesta única", "POST", "/api/formularios", res.Estado, fmt.Sprintf("id=%s respuesta_unica=%v", formID, res.Cuerpo["respuesta_unica"]))

	esquemaFicha := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"rut":          map[string]any{"type": "string", "format": "rut"},
			"calificacion": map[string]any{"type": "integer", "minimum": 1, "maximum": 5},
			"comentario":   map[string]any{"type": "string", "maxLength": 200},
		},
		"required":             []any{"rut", "calificacion"},
		"additionalProperties": false,
	}

	res = a.pedirConToken(tokForm, http.MethodPost, "/api/formularios/"+formID+"/versiones", "resp-e2e-03", map[string]any{
		"esquema": esquemaFicha,
	})
	exigir(res, http.StatusCreated)
	verID := texto(res, "id")
	r.nombrar(verID, "V")
	r.paso("Crear borrador con esquema 2020-12 (incluye rut)", "POST", "/api/formularios/"+formID+"/versiones", res.Estado, fmt.Sprintf("id=%s estado=%v", verID, res.Cuerpo["estado"]))

	// 3. RN-FOR-05 / MF-24: iniciar respuesta sobre versión en borrador -> 409.
	res = a.pedirConToken(tokOpA, http.MethodPost, "/api/respuestas", "resp-e2e-04", map[string]any{
		"formulario_id": formID,
		"version_id":    verID,
	})
	exigir(res, http.StatusConflict)
	r.paso("Rechazar respuesta sobre versión en borrador (RN-FOR-05)", "POST", "/api/respuestas", res.Estado, detalle(res))

	// Publicar v1.
	res = a.pedirConToken(tokForm, http.MethodPost, "/api/formularios/"+formID+"/versiones/"+verID+"/publicar", "resp-e2e-05", nil)
	exigir(res, http.StatusOK)
	r.paso("Publicar la versión", "POST", "/api/formularios/"+formID+"/versiones/"+verID+"/publicar", res.Estado, fmt.Sprintf("estado=%v", res.Cuerpo["estado"]))

	// 4. RN-FOR-12 / MF-33: 10 inicios concurrentes para el mismo usuario y sujeto -> 201x1, 409x9.
	carreraInicio := a.enParalelo(10, func(i int) int {
		return a.pedirConToken(tokOpA, http.MethodPost, "/api/respuestas", fmt.Sprintf("resp-e2e-ini-%02d", i), map[string]any{
			"formulario_id": formID,
			"version_id":    verID,
			"sujeto_tipo":   "atencion",
			"sujeto_id":     "AT-001",
			"datos":         map[string]any{"comentario": centinelaDatosE2E},
		}).Estado
	})
	assert.Equal(t, map[int]int{http.StatusCreated: 1, http.StatusConflict: 9}, carreraInicio)
	r.paso("10 inicios simultáneos del mismo usuario y sujeto (RN-FOR-12)", "POST", "/api/respuestas", conteo(carreraInicio), "una sola respuesta por sujeto")

	// Obtener el ID del único borrador creado por operador A.
	res = a.pedirConToken(tokOpA, http.MethodGet, "/api/respuestas", "resp-e2e-06", nil)
	exigir(res, http.StatusOK)
	require.EqualValues(t, 1, res.Cuerpo["total"])
	respID := primerID(res).(string)
	r.nombrar(respID, "R")
	r.paso("Listar mis respuestas", "GET", "/api/respuestas", res.Estado, fmt.Sprintf("total=%v primero=%s", res.Cuerpo["total"], respID))

	// 5. Guardar borrador con RUT inválido (validación parcial) -> 422 por campo sin repetir contenido.
	res = a.pedirConToken(tokOpA, http.MethodPut, "/api/respuestas/"+respID, "resp-e2e-07", map[string]any{
		"datos": map[string]any{"rut": "12345678-0", "comentario": centinelaDatosE2E},
	})
	exigir(res, http.StatusUnprocessableEntity)
	assert.Equal(t, "/datos/rut", ubicaciones(res))
	r.paso("Rechazar borrador con RUT inválido (validación parcial)", "PUT", "/api/respuestas/"+respID, res.Estado, "errores en "+ubicaciones(res))

	// Guardar borrador parcial válido (sin obligatorios completos aún).
	res = a.pedirConToken(tokOpA, http.MethodPut, "/api/respuestas/"+respID, "resp-e2e-08", map[string]any{
		"datos": map[string]any{"rut": "12.345.678-5", "comentario": centinelaDatosE2E},
	})
	exigir(res, http.StatusOK)
	r.paso("Guardar borrador parcial sin obligatorios completos", "PUT", "/api/respuestas/"+respID, res.Estado, fmt.Sprintf("estado=%v", res.Cuerpo["estado"]))

	// 6. RN-FOR-09 / MF-14: Operador B no puede leer, editar ni enviar el borrador de A -> 403;
	// respuestas:administrar sí puede consultar y listar todas.
	exigir(a.pedirConToken(tokOpB, http.MethodGet, "/api/respuestas/"+respID, "resp-e2e-09", nil), http.StatusForbidden)
	exigir(a.pedirConToken(tokOpB, http.MethodPut, "/api/respuestas/"+respID, "resp-e2e-10", map[string]any{
		"datos": map[string]any{"comentario": "ajeno"},
	}), http.StatusForbidden)
	exigir(a.pedirConToken(tokOpB, http.MethodPost, "/api/respuestas/"+respID+"/enviar", "resp-e2e-11", map[string]any{}), http.StatusForbidden)
	r.paso("Otro operador no lee, edita ni envía la respuesta ajena (RN-FOR-09)", "GET/PUT/POST", "/api/respuestas/"+respID, "403×3", "solo el autor")

	res = a.pedirConToken(tokOpB, http.MethodGet, "/api/respuestas", "resp-e2e-12", nil)
	exigir(res, http.StatusOK)
	assert.EqualValues(t, 0, res.Cuerpo["total"])
	r.paso("El otro operador no ve respuestas ajenas en el listado", "GET", "/api/respuestas", res.Estado, fmt.Sprintf("total=%v", res.Cuerpo["total"]))

	res = a.pedirConToken(tokAdminResp, http.MethodGet, "/api/respuestas/"+respID, "resp-e2e-13", nil)
	exigir(res, http.StatusOK)
	assert.Equal(t, respID, texto(res, "id"))
	r.paso("respuestas:administrar lee cualquier respuesta", "GET", "/api/respuestas/"+respID, res.Estado, fmt.Sprintf("id=%s", texto(res, "id")))

	// 7. RN-FOR-06 / MF-25: envío sin calificación obligatoria -> 422 por campo.
	res = a.pedirConToken(tokOpA, http.MethodPost, "/api/respuestas/"+respID+"/enviar", "resp-e2e-14", map[string]any{})
	exigir(res, http.StatusUnprocessableEntity)
	assert.Equal(t, "/datos/calificacion", ubicaciones(res))
	r.paso("Rechazar envío sin campo obligatorio (RN-FOR-06)", "POST", "/api/respuestas/"+respID+"/enviar", res.Estado, "errores en "+ubicaciones(res))

	// 8. RN-FOR-07 / MF-27: 10 envíos concurrentes válidos -> exactamente 200x1 y 409x9.
	datosFinales := map[string]any{
		"rut":          "12.345.678-5",
		"calificacion": 5,
		"comentario":   centinelaDatosE2E,
	}
	carreraEnvio := a.enParalelo(10, func(i int) int {
		return a.pedirConToken(tokOpA, http.MethodPost, "/api/respuestas/"+respID+"/enviar", fmt.Sprintf("resp-e2e-env-%02d", i), map[string]any{
			"datos": datosFinales,
		}).Estado
	})
	assert.Equal(t, map[int]int{http.StatusOK: 1, http.StatusConflict: 9}, carreraEnvio)
	r.paso("10 envíos simultáneos (RN-FOR-07)", "POST", "/api/respuestas/"+respID+"/enviar", conteo(carreraEnvio), "un solo envío gana")

	// Verificar estado enviada, hash_contenido y enviada_en.
	res = a.pedirConToken(tokOpA, http.MethodGet, "/api/respuestas/"+respID, "resp-e2e-15", nil)
	exigir(res, http.StatusOK)
	assert.Equal(t, "enviada", texto(res, "estado"))
	assert.NotEmpty(t, texto(res, "hash_contenido"))
	assert.NotEmpty(t, texto(res, "enviada_en"))
	r.paso("Respuesta enviada con hash e instante de envío", "GET", "/api/respuestas/"+respID, res.Estado, fmt.Sprintf("estado=%v hash_contenido=%t enviada_en=%t",
		res.Cuerpo["estado"], texto(res, "hash_contenido") != "", texto(res, "enviada_en") != ""))

	// 9. RN-FOR-04: no se puede volver a editar ni reenviar una respuesta enviada -> 409.
	exigir(a.pedirConToken(tokOpA, http.MethodPut, "/api/respuestas/"+respID, "resp-e2e-16", map[string]any{
		"datos": datosFinales,
	}), http.StatusConflict)
	exigir(a.pedirConToken(tokOpA, http.MethodPost, "/api/respuestas/"+respID+"/enviar", "resp-e2e-17", map[string]any{}), http.StatusConflict)
	r.paso("Una respuesta enviada no se edita ni se reenvía (RN-FOR-04)", "PUT/POST", "/api/respuestas/"+respID, "409×2", "inmutable")

	// 10. RN-FOR-05: tras archivar el formulario no se pueden iniciar nuevas respuestas -> 409.
	exigir(a.pedirConToken(tokForm, http.MethodPost, "/api/formularios/"+formID+"/archivar", "resp-e2e-18", nil), http.StatusOK)
	exigir(a.pedirConToken(tokOpB, http.MethodPost, "/api/respuestas", "resp-e2e-19", map[string]any{
		"formulario_id": formID,
		"version_id":    verID,
		"sujeto_tipo":   "atencion",
		"sujeto_id":     "AT-002",
	}), http.StatusConflict)
	r.paso("Formulario archivado no acepta respuestas nuevas (RN-FOR-05)", "POST", "/api/respuestas", 409, "tras archivar F1")

	// 11. MF-29 y MF-40: auditoría registra exactamente crear, editar y enviar (sin duplicados
	// de las carreras) y ni los logs ni la auditoría exponen el contenido de la respuesta.
	res = a.pedirConToken(tokForm, http.MethodGet, "/api/auditoria?recurso=respuesta&limite=100", "resp-e2e-20", nil)
	exigir(res, http.StatusOK)
	assert.EqualValues(t, 3, res.Cuerpo["total"], "solo 1 crear + 1 editar + 1 enviar en auditoría")
	assert.NotContains(t, fmt.Sprint(res.Cuerpo), centinelaDatosE2E, "la auditoría no debe exponer contenido de respuestas")
	elementos, _ := res.Cuerpo["elementos"].([]any)
	lineas := []string{}
	// La API entrega lo más reciente primero; el reporte va en orden cronológico.
	for i := len(elementos) - 1; i >= 0; i-- {
		e, _ := elementos[i].(map[string]any)
		lineas = append(lineas, fmt.Sprintf("- %v %v %v (request_id=%s)", e["accion"], e["recurso"], e["recurso_id"], prefijoRequest(e["request_id"])))
	}
	lineas = append(lineas, "", fmt.Sprintf("Total: %v. Los 9 inicios y los 9 envíos perdedores, los rechazos y los intentos ajenos no dejan registro.", res.Cuerpo["total"]))
	r.seccion("Auditoría de respuestas en orden cronológico", lineas...)

	logs := a.logs.String()
	assert.NotContains(t, logs, centinelaDatosE2E, "los logs nunca deben contener el contenido de respuestas (MF-40)")
	assert.Contains(t, logs, `"request_id":"resp-e2e-08"`)
	r.seccion("Logs y auditoría", "- Sin el contenido de las respuestas, con `request_id` propagado.")
	return r
}
