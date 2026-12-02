package e2e

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// zonasE2E son las zonas horarias en que debe dar el mismo golden (DAS §9).
var zonasE2E = []string{"America/Santiago", "UTC", "Pacific/Auckland"}

// centinelaContenido va dentro del esquema: no puede aparecer en los logs (MF-40).
const centinelaContenido = "centinela-contenido-e2e"

// TestE2EFlujoFormularios recorre el ciclo de vida de formularios y versiones con el
// binario real contra PostgreSQL real, con rechazos por regla, dos carreras concurrentes
// y la auditoría resultante (RN-FOR-01, 02, 03, 10, 12; MF-20 a MF-23, MF-29, MF-34).
// El escenario de respuestas se suma con el issue #11.
func TestE2EFlujoFormularios(t *testing.T) {
	for _, zona := range zonasE2E {
		t.Run(strings.ReplaceAll(zona, "/", "_"), func(t *testing.T) {
			a := levantarAPI(t, zona)
			r := escenarioFormularios(t, a)
			compararConGolden(t, "flujo_formularios", r.String())
		})
	}
}

func escenarioFormularios(t *testing.T, a *apiReal) *reporte {
	r := nuevoReporte("E2E: formularios y versiones contra PostgreSQL real")
	n := 0
	req := func() string { n++; return fmt.Sprintf("e2e-%02d", n) }

	esquema := func(campos ...string) map[string]any {
		props := map[string]any{}
		for _, c := range campos {
			props[c] = map[string]any{"type": "string", "maxLength": 100, "title": centinelaContenido}
		}
		return map[string]any{"type": "object", "properties": props}
	}
	exigir := func(res respuestaHTTP, estado int) {
		t.Helper()
		require.Equal(t, estado, res.Estado, "%v", res.Cuerpo)
		if estado >= 400 {
			require.Contains(t, res.Tipo, "application/problem+json", "errores en RFC 9457")
		}
	}

	// --- Salud ---
	res := a.pedir(http.MethodGet, "/readyz", "", nil)
	exigir(res, 200)
	r.paso("PostgreSQL disponible", "GET", "/readyz", res.Estado, fmt.Sprintf("checks.postgres=%v", campo(res, "checks", "postgres")))

	// --- Formulario ---
	res = a.pedir(http.MethodPost, "/api/formularios", req(), map[string]any{
		"codigo": "encuesta-e2e", "nombre": "Encuesta e2e", "categoria": "encuesta", "respuesta_unica": true,
	})
	exigir(res, 201)
	f1 := texto(res, "id")
	r.nombrar(f1, "F")
	r.paso("Crear formulario con código", "POST", "/api/formularios", res.Estado, fmt.Sprintf("id=%s estado=%v codigo=%v respuesta_unica=%v",
		f1, res.Cuerpo["estado"], res.Cuerpo["codigo"], res.Cuerpo["respuesta_unica"]))

	res = a.pedir(http.MethodPost, "/api/formularios", req(), map[string]any{"codigo": "encuesta-e2e", "nombre": "Duplicado"})
	exigir(res, 409)
	r.paso("Rechazar código repetido", "POST", "/api/formularios", res.Estado, detalle(res))

	res = a.pedir(http.MethodPost, "/api/formularios", req(), map[string]any{"codigo": "Con Espacios", "nombre": ""})
	exigir(res, 422)
	r.paso("Rechazar entrada inválida en el contrato", "POST", "/api/formularios", res.Estado, "errores en "+ubicaciones(res))

	res = a.pedir(http.MethodGet, "/api/formularios?codigo=encuesta-e2e", "", nil)
	exigir(res, 200)
	r.paso("Buscar por código", "GET", "/api/formularios?codigo=encuesta-e2e", res.Estado, fmt.Sprintf("total=%v primero=%v", res.Cuerpo["total"], primerID(res)))

	// --- Versiones ---
	rutaVersiones := "/api/formularios/" + f1 + "/versiones"
	res = a.pedir(http.MethodPost, rutaVersiones, req(), map[string]any{"esquema": esquema("nombre")})
	exigir(res, 201)
	v1 := texto(res, "id")
	r.nombrar(v1, "V")
	r.paso("Crear borrador", "POST", rutaVersiones, res.Estado, fmt.Sprintf("id=%s numero=%v estado=%v", v1, res.Cuerpo["numero"], res.Cuerpo["estado"]))

	res = a.pedir(http.MethodPost, rutaVersiones, req(), nil)
	exigir(res, 409)
	r.paso("Rechazar segundo borrador (RN-FOR-02)", "POST", rutaVersiones, res.Estado, detalle(res))

	rutaV1 := rutaVersiones + "/" + v1
	res = a.pedir(http.MethodPut, rutaV1, req(), map[string]any{"esquema": esquema("nombre", "correo"), "notas": "Agrega correo."})
	exigir(res, 200)
	r.paso("Editar borrador", "PUT", rutaV1, res.Estado, fmt.Sprintf("campos=%s notas=%v", campos(res), res.Cuerpo["notas"]))

	res = a.pedir(http.MethodPut, rutaV1, req(), map[string]any{"esquema": map[string]any{"type": "array"}})
	exigir(res, 422)
	r.paso("Rechazar esquema cuya raíz no es objeto", "PUT", rutaV1, res.Estado, "errores en "+ubicaciones(res))

	res = a.pedir(http.MethodPut, rutaV1, req(), map[string]any{"esquema": map[string]any{
		"type": "object", "properties": map[string]any{"x": map[string]any{"$ref": "https://ejemplo.invalid/esquema.json"}},
	}})
	exigir(res, 422)
	r.paso("Rechazar $ref externo: el servidor no descarga esquemas (MF-28)", "PUT", rutaV1, res.Estado, "errores en "+ubicaciones(res))

	res = a.pedir(http.MethodPut, rutaV1, req(), map[string]any{"esquema": map[string]any{
		"type": "object", "properties": map[string]any{"x": map[string]any{"type": "texto"}},
	}})
	exigir(res, 422)
	r.paso("Rechazar esquema que no cumple JSON Schema 2020-12", "PUT", rutaV1, res.Estado, "errores en "+ubicaciones(res))

	// Carrera 1: diez publicaciones simultáneas del mismo borrador (MF-20). El resultado
	// esperado (una gana) lo fija el golden, así una regresión se ve como diferencia ahí.
	rutaPublicar := rutaV1 + "/publicar"
	carrera := a.enParalelo(10, func(i int) int {
		return a.pedir(http.MethodPost, rutaPublicar, fmt.Sprintf("e2e-publicar-%02d", i), nil).Estado
	})
	r.paso("10 publicaciones simultáneas (RN-FOR-01)", "POST", rutaPublicar, conteo(carrera), "una sola gana")

	res = a.pedir(http.MethodPut, rutaV1, req(), map[string]any{"esquema": esquema("otro")})
	exigir(res, 409)
	r.paso("Rechazar edición de versión publicada (RN-FOR-01)", "PUT", rutaV1, res.Estado, detalle(res))

	res = a.pedir(http.MethodGet, "/api/formularios/"+f1, "", nil)
	exigir(res, 200)
	r.paso("Versión vigente", "GET", "/api/formularios/"+f1, res.Estado, fmt.Sprintf("version_vigente=%v numero=%v",
		campo(res, "version_vigente", "id"), campo(res, "version_vigente", "numero")))

	res = a.pedir(http.MethodPost, rutaVersiones, req(), nil)
	exigir(res, 201)
	v2 := texto(res, "id")
	r.nombrar(v2, "V")
	r.paso("Nuevo borrador copia la última versión", "POST", rutaVersiones, res.Estado, fmt.Sprintf("id=%s numero=%v campos=%s", v2, res.Cuerpo["numero"], campos(res)))

	res = a.pedir(http.MethodGet, rutaVersiones, "", nil)
	exigir(res, 200)
	r.paso("Listar versiones", "GET", rutaVersiones, res.Estado, fmt.Sprintf("total=%v numeros=%s", res.Cuerpo["total"], numeros(res)))

	// Carrera 2: veinte borradores simultáneos sobre un formulario nuevo (MF-22).
	res = a.pedir(http.MethodPost, "/api/formularios", req(), map[string]any{"nombre": "Carrera de borradores"})
	exigir(res, 201)
	f2 := texto(res, "id")
	r.nombrar(f2, "F")
	r.paso("Crear formulario sin código", "POST", "/api/formularios", res.Estado, fmt.Sprintf("id=%s respuesta_unica=%v", f2, res.Cuerpo["respuesta_unica"]))
	rutaVersionesF2 := "/api/formularios/" + f2 + "/versiones"
	carrera = a.enParalelo(20, func(i int) int {
		return a.pedir(http.MethodPost, rutaVersionesF2, fmt.Sprintf("e2e-borrador-%02d", i),
			map[string]any{"esquema": esquema("campo")}).Estado
	})
	r.paso("20 borradores simultáneos (RN-FOR-02)", "POST", rutaVersionesF2, conteo(carrera), "uno solo se crea")

	// --- Metadatos y archivo ---
	res = a.pedir(http.MethodPatch, "/api/formularios/"+f1, req(), map[string]any{"nombre": "Encuesta e2e 2026", "respuesta_unica": false})
	exigir(res, 200)
	r.paso("Modificar metadatos", "PATCH", "/api/formularios/"+f1, res.Estado, fmt.Sprintf("nombre=%v respuesta_unica=%v codigo=%v",
		res.Cuerpo["nombre"], res.Cuerpo["respuesta_unica"], res.Cuerpo["codigo"]))

	rutaArchivar := "/api/formularios/" + f1 + "/archivar"
	res = a.pedir(http.MethodPost, rutaArchivar, req(), nil)
	exigir(res, 200)
	r.paso("Archivar", "POST", rutaArchivar, res.Estado, fmt.Sprintf("estado=%v", res.Cuerpo["estado"]))
	res = a.pedir(http.MethodPost, rutaArchivar, req(), nil)
	exigir(res, 200)
	r.paso("Archivar de nuevo es idempotente", "POST", rutaArchivar, res.Estado, fmt.Sprintf("estado=%v", res.Cuerpo["estado"]))

	res = a.pedir(http.MethodPut, rutaVersiones+"/"+v2, req(), map[string]any{"esquema": esquema("x")})
	exigir(res, 409)
	r.paso("Rechazar cambios en formulario archivado", "PUT", rutaVersiones+"/"+v2, res.Estado, detalle(res))

	res = a.pedir(http.MethodGet, "/api/formularios/00000000-0000-4000-8000-000000000000", "", nil)
	exigir(res, 404)
	r.paso("Formulario inexistente", "GET", "/api/formularios/{uuid}", res.Estado, detalle(res))

	// --- Auditoría (MF-29, MF-34) ---
	res = a.pedir(http.MethodGet, "/api/auditoria?recurso_id="+f1, "", nil)
	exigir(res, 200)
	r.paso("Auditoría del formulario", "GET", "/api/auditoria?recurso_id="+f1, res.Estado, fmt.Sprintf("total=%v", res.Cuerpo["total"]))
	res = a.pedir(http.MethodGet, "/api/auditoria?limite=100", "", nil)
	exigir(res, 200)
	elementos, _ := res.Cuerpo["elementos"].([]any)
	require.Len(t, elementos, int(res.Cuerpo["total"].(float64)), "toda la auditoría cabe en una página")
	lineasAuditoria := []string{}
	// La API entrega lo más reciente primero; el reporte va en orden cronológico.
	for i := len(elementos) - 1; i >= 0; i-- {
		e, _ := elementos[i].(map[string]any)
		id := fmt.Sprint(e["recurso_id"])
		if e["recurso"] == "version" {
			r.nombrar(id, "V") // el borrador que ganó la carrera 2 aparece recién aquí
		}
		lineasAuditoria = append(lineasAuditoria, fmt.Sprintf("- %v %v %s (request_id=%s)",
			e["accion"], e["recurso"], id, prefijoRequest(e["request_id"])))
	}
	lineasAuditoria = append(lineasAuditoria, "", fmt.Sprintf("Total de registros: %v. Uno por cambio exitoso: "+
		"los rechazos, los 9 perdedores de la carrera 1, los 19 de la carrera 2 y el segundo archivado no dejan registro.", res.Cuerpo["total"]))
	r.seccion("Auditoría en orden cronológico", lineasAuditoria...)

	// --- Logs (MF-40) ---
	logs := a.logs.String()
	require.NotContains(t, logs, centinelaContenido, "los logs no deben tener contenido de formularios")
	require.Contains(t, logs, `"request_id":"e2e-01"`, "los logs llevan el X-Request-Id")
	r.seccion("Logs", "- JSON con `request_id` propagado y sin el contenido de los esquemas.")
	return r
}

func texto(res respuestaHTTP, clave string) string {
	v, _ := res.Cuerpo[clave].(string)
	return v
}

func campo(res respuestaHTTP, claves ...string) any {
	var actual any = res.Cuerpo
	for _, c := range claves {
		m, ok := actual.(map[string]any)
		if !ok {
			return nil
		}
		actual = m[c]
	}
	return actual
}

func detalle(res respuestaHTTP) string { return fmt.Sprint(res.Cuerpo["detail"]) }

func ubicaciones(res respuestaHTTP) string {
	errores, _ := res.Cuerpo["errors"].([]any)
	lugares := make([]string, 0, len(errores))
	for _, e := range errores {
		if m, ok := e.(map[string]any); ok {
			lugares = append(lugares, fmt.Sprint(m["location"]))
		}
	}
	sort.Strings(lugares)
	return strings.Join(lugares, ", ")
}

func campos(res respuestaHTTP) string {
	props, _ := campo(res, "esquema", "properties").(map[string]any)
	nombres := make([]string, 0, len(props))
	for k := range props {
		nombres = append(nombres, k)
	}
	sort.Strings(nombres)
	return strings.Join(nombres, ",")
}

func numeros(res respuestaHTTP) string {
	elementos, _ := res.Cuerpo["elementos"].([]any)
	partes := make([]string, 0, len(elementos))
	for _, e := range elementos {
		if m, ok := e.(map[string]any); ok {
			partes = append(partes, fmt.Sprint(m["numero"]))
		}
	}
	return strings.Join(partes, ",")
}

func primerID(res respuestaHTTP) any {
	elementos, _ := res.Cuerpo["elementos"].([]any)
	if len(elementos) == 0 {
		return nil
	}
	m, _ := elementos[0].(map[string]any)
	return m["id"]
}

// prefijoRequest quita el número de las peticiones paralelas ("e2e-publicar-07"): cuál
// gana la carrera varía entre corridas, pero el tipo de petición no.
func prefijoRequest(v any) string {
	s := fmt.Sprint(v)
	for _, p := range []string{"e2e-publicar-", "e2e-borrador-", "resp-e2e-ini-", "resp-e2e-env-"} {
		if strings.HasPrefix(s, p) {
			return p + "NN"
		}
	}
	return s
}
