package esquema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// Límites y constantes de seguridad y meta-validación (RN-FOR-08, MF-28).
const (
	// URIDraft202012 es el identificador oficial del borrador JSON Schema soportado.
	URIDraft202012 = "https://json-schema.org/draft/2020-12/schema"
	// MaxBytesEsquema limita el tamaño JSON serializado del esquema (alineado con HTTP 256 KiB).
	MaxBytesEsquema = 256 * 1024
	// MaxProfundidadEsquema limita la anidación máxima de objetos/arreglos en un esquema.
	MaxProfundidadEsquema = 16
	// MaxPropiedadesRaiz limita la cantidad de campos definidos en la raíz del formulario.
	MaxPropiedadesRaiz = 200
	// MaxNodosEsquema limita el total de nodos JSON del esquema para evitar esquemas explosivos.
	MaxNodosEsquema = 5000

	uriEsquemaInterno = "urn:formularios:esquema"
)

// ModoValidacion controla si se exigen campos obligatorios al validar contenido.
type ModoValidacion int

const (
	// ModoCompleto exige todas las reglas del esquema, incluidos los campos obligatorios (envío).
	ModoCompleto ModoValidacion = iota
	// ModoParcial valida tipos, formatos y restricciones de los campos presentes sin exigir obligatorios (borrador).
	ModoParcial
)

// ErrorCampo describe un error de validación asociado a un puntero JSON (RFC 6901).
type ErrorCampo struct {
	Puntero string
	Mensaje string
	Valor   any
}

// ErrorValidacion agrupa errores de validación de esquema o de contenido por campo.
type ErrorValidacion struct {
	Detalle string
	Errores []ErrorCampo
}

func (e *ErrorValidacion) Error() string {
	if e.Detalle != "" {
		return e.Detalle
	}
	return "los datos no cumplen el esquema"
}

// Compilado mantiene un esquema JSON Schema 2020-12 ya validado y compilado, listo para
// validar contenido en modo parcial (borradores) y en modo completo (envío).
type Compilado struct {
	completo *jsonschema.Schema
	parcial  *jsonschema.Schema
}

var errReferenciaExternaProhibida = errors.New("referencia externa prohibida")

// cargadorBloqueado impide cualquier carga externa (HTTP, disco o esquemas ajenos) al compilar (MF-28).
type cargadorBloqueado struct{}

func (cargadorBloqueado) Load(_ string) (any, error) {
	return nil, errReferenciaExternaProhibida
}

// Compilar verifica límites de tamaño/profundidad, prohíbe $ref externos, meta-valida contra
// JSON Schema Draft 2020-12 y compila las variantes completa y parcial del esquema.
func Compilar(esquema map[string]any) (*Compilado, error) {
	if esquema == nil {
		return nil, &ErrorValidacion{
			Detalle: "El esquema del formulario no es válido.",
			Errores: []ErrorCampo{{
				Puntero: "/esquema",
				Mensaje: "El esquema del formulario es obligatorio.",
			}},
		}
	}

	doc, tamanoBytes, err := normalizarJSON(esquema)
	if err != nil {
		return nil, &ErrorValidacion{
			Detalle: "El esquema del formulario no es válido.",
			Errores: []ErrorCampo{{
				Puntero: "/esquema",
				Mensaje: "El esquema contiene valores JSON inválidos.",
			}},
		}
	}
	if tamanoBytes > MaxBytesEsquema {
		return nil, &ErrorValidacion{
			Detalle: "El esquema del formulario no es válido.",
			Errores: []ErrorCampo{{
				Puntero: "/esquema",
				Mensaje: fmt.Sprintf("El esquema excede el tamaño máximo permitido de %d KiB.", MaxBytesEsquema/1024),
			}},
		}
	}

	raiz, ok := doc.(map[string]any)
	if !ok {
		return nil, &ErrorValidacion{
			Detalle: "El esquema del formulario no es válido.",
			Errores: []ErrorCampo{{
				Puntero: "/esquema",
				Mensaje: "El esquema debe ser un objeto JSON.",
			}},
		}
	}

	if errores := inspeccionarEsquema(raiz); len(errores) > 0 {
		return nil, &ErrorValidacion{
			Detalle: "El esquema del formulario no es válido.",
			Errores: ordenarYDepurar(errores),
		}
	}

	completo, err := compilarDocumento(raiz)
	if err != nil {
		return nil, traducirErrorCompilacion(err)
	}

	docParcial := quitarObligatoriosSubesquema(raiz)
	parcial, err := compilarDocumento(docParcial)
	if err != nil {
		return nil, traducirErrorCompilacion(err)
	}

	return &Compilado{
		completo: completo,
		parcial:  parcial,
	}, nil
}

// Validar verifica el contenido contra el esquema compilado en el modo indicado.
func (e *Compilado) Validar(contenido map[string]any, modo ModoValidacion) error {
	if e == nil {
		return errors.New("esquema no compilado")
	}
	if contenido == nil {
		contenido = map[string]any{}
	}

	doc, _, err := normalizarJSON(contenido)
	if err != nil {
		return &ErrorValidacion{
			Detalle: "Los datos de la respuesta no cumplen el esquema del formulario.",
			Errores: []ErrorCampo{{
				Puntero: "/datos",
				Mensaje: "Los datos contienen valores JSON inválidos.",
			}},
		}
	}

	objetivo := e.completo
	if modo == ModoParcial {
		objetivo = e.parcial
	}

	if err := objetivo.Validate(doc); err != nil {
		var verr *jsonschema.ValidationError
		if errors.As(err, &verr) {
			return &ErrorValidacion{
				Detalle: "Los datos de la respuesta no cumplen el esquema del formulario.",
				Errores: ordenarYDepurar(traducirErrorValidacion(verr, "/datos", false)),
			}
		}
		return &ErrorValidacion{
			Detalle: "Los datos de la respuesta no cumplen el esquema del formulario.",
			Errores: []ErrorCampo{{
				Puntero: "/datos",
				Mensaje: "Los datos no cumplen el esquema del formulario.",
			}},
		}
	}
	return nil
}

// ValidarEnvio valida el contenido en modo completo (incluyendo campos obligatorios).
func (e *Compilado) ValidarEnvio(contenido map[string]any) error {
	return e.Validar(contenido, ModoCompleto)
}

// ValidarBorrador valida el contenido en modo parcial (tipos y formatos sí, obligatorios no).
func (e *Compilado) ValidarBorrador(contenido map[string]any) error {
	return e.Validar(contenido, ModoParcial)
}

func compilarDocumento(doc map[string]any) (*jsonschema.Schema, error) {
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	c.AssertFormat()
	c.UseLoader(cargadorBloqueado{})
	registrarFormatos(c)

	if err := c.AddResource(uriEsquemaInterno, doc); err != nil {
		return nil, err
	}
	return c.Compile(uriEsquemaInterno)
}

// normalizarJSON serializa y decodifica con json.Number para medir el tamaño exacto en bytes,
// clonar el mapa de entrada y aceptar tipos numéricos nativos de Go (int, int64, float64).
func normalizarJSON(valor any) (any, int, error) {
	crudo, err := json.Marshal(valor)
	if err != nil {
		return nil, 0, err
	}
	dec := json.NewDecoder(bytes.NewReader(crudo))
	dec.UseNumber()
	var normalizado any
	if err := dec.Decode(&normalizado); err != nil {
		return nil, len(crudo), err
	}
	return normalizado, len(crudo), nil
}

// inspeccionarEsquema valida las reglas estructurales de la raíz, los límites de profundidad/nodos
// y la prohibición de referencias externas antes de compilar con Draft 2020-12.
func inspeccionarEsquema(raiz map[string]any) []ErrorCampo {
	var errores []ErrorCampo

	if tipo, _ := raiz["type"].(string); tipo != "object" {
		errores = append(errores, ErrorCampo{
			Puntero: "/esquema/type",
			Mensaje: `La raíz del esquema debe tener "type": "object".`,
			Valor:   raiz["type"],
		})
	}

	if draft, existe := raiz["$schema"]; existe {
		uri, ok := draft.(string)
		if !ok || uri != URIDraft202012 {
			errores = append(errores, ErrorCampo{
				Puntero: "/esquema/$schema",
				Mensaje: fmt.Sprintf("El esquema debe declarar JSON Schema Draft 2020-12 (%s).", URIDraft202012),
				Valor:   draft,
			})
		}
	}

	if props, existe := raiz["properties"]; existe {
		mapa, ok := props.(map[string]any)
		switch {
		case !ok:
			errores = append(errores, ErrorCampo{
				Puntero: "/esquema/properties",
				Mensaje: "Las propiedades del esquema deben ser un objeto.",
			})
		case len(mapa) > MaxPropiedadesRaiz:
			errores = append(errores, ErrorCampo{
				Puntero: "/esquema/properties",
				Mensaje: fmt.Sprintf("El esquema no puede tener más de %d campos en la raíz.", MaxPropiedadesRaiz),
			})
		}
	}

	estado := &estadoInspeccion{}
	estado.recorrer(raiz, nil, 1, false)
	errores = append(errores, estado.errores...)
	return errores
}

type estadoInspeccion struct {
	nodos       int
	limiteNodos bool
	errores     []ErrorCampo
}

func (e *estadoInspeccion) recorrer(nodo any, ruta []string, profundidad int, enMapaDePropiedades bool) {
	if e.limiteNodos {
		return
	}
	e.nodos++
	if e.nodos > MaxNodosEsquema {
		e.limiteNodos = true
		e.errores = append(e.errores, ErrorCampo{
			Puntero: "/esquema",
			Mensaje: fmt.Sprintf("El esquema excede el máximo de %d nodos permitidos.", MaxNodosEsquema),
		})
		return
	}
	if profundidad > MaxProfundidadEsquema {
		e.errores = append(e.errores, ErrorCampo{
			Puntero: punteroJSON("/esquema", ruta...),
			Mensaje: fmt.Sprintf("El esquema excede la profundidad máxima permitida de %d niveles.", MaxProfundidadEsquema),
		})
		return
	}

	switch v := nodo.(type) {
	case map[string]any:
		for clave, hijo := range v {
			siguienteRuta := append(append([]string(nil), ruta...), clave)
			if !enMapaDePropiedades {
				e.verificarReferencia(clave, hijo, siguienteRuta)
			}
			esMapaDeSubesquemas := !enMapaDePropiedades && esContenedorNombradoDeSubesquemas(clave)
			e.recorrer(hijo, siguienteRuta, profundidad+1, esMapaDeSubesquemas)
		}
	case []any:
		for i, hijo := range v {
			siguienteRuta := append(append([]string(nil), ruta...), fmt.Sprintf("%d", i))
			e.recorrer(hijo, siguienteRuta, profundidad+1, false)
		}
	}
}

func (e *estadoInspeccion) verificarReferencia(clave string, valor any, ruta []string) {
	switch clave {
	case "$ref", "$dynamicRef":
		ref, ok := valor.(string)
		if ok && !strings.HasPrefix(ref, "#") {
			e.errores = append(e.errores, ErrorCampo{
				Puntero: punteroJSON("/esquema", ruta...),
				Mensaje: "No se permiten referencias externas ($ref remoto); solo se admiten referencias internas (#/...).",
			})
		}
	case "$id":
		id, ok := valor.(string)
		if ok && tieneEsquemaExterno(id) {
			e.errores = append(e.errores, ErrorCampo{
				Puntero: punteroJSON("/esquema", ruta...),
				Mensaje: "No se permiten identificadores externos en $id.",
			})
		}
	}
}

func tieneEsquemaExterno(uri string) bool {
	limpia := strings.TrimSpace(strings.ToLower(uri))
	if limpia == "" || strings.HasPrefix(limpia, "#") {
		return false
	}
	return strings.Contains(limpia, "://") || strings.HasPrefix(limpia, "file:") || strings.HasPrefix(limpia, "urn:")
}

func esContenedorNombradoDeSubesquemas(clave string) bool {
	switch clave {
	case "properties", "patternProperties", "$defs", "definitions", "dependentSchemas":
		return true
	default:
		return false
	}
}

// quitarObligatoriosSubesquema clona un subesquema removiendo las restricciones de presencia
// obligatoria (required, dependentRequired, minProperties) para validar borradores parciales,
// preservando intactos los nombres de campos dentro de properties/$defs.
func quitarObligatoriosSubesquema(sub map[string]any) map[string]any {
	copia := make(map[string]any, len(sub))
	for clave, valor := range sub {
		switch clave {
		case "required", "dependentRequired", "minProperties":
			continue
		case "properties", "patternProperties", "$defs", "definitions", "dependentSchemas":
			if mapa, ok := valor.(map[string]any); ok {
				copia[clave] = quitarObligatoriosMapaSubesquemas(mapa)
			} else {
				copia[clave] = clonarValorJSON(valor)
			}
		case "items", "additionalProperties", "additionalItems", "contains", "not",
			"then", "else", "propertyNames", "unevaluatedProperties", "unevaluatedItems":
			if mapa, ok := valor.(map[string]any); ok {
				copia[clave] = quitarObligatoriosSubesquema(mapa)
			} else {
				copia[clave] = clonarValorJSON(valor)
			}
		case "allOf", "anyOf", "oneOf", "prefixItems":
			if lista, ok := valor.([]any); ok {
				copia[clave] = quitarObligatoriosListaSubesquemas(lista)
			} else {
				copia[clave] = clonarValorJSON(valor)
			}
		default:
			copia[clave] = clonarValorJSON(valor)
		}
	}
	return copia
}

func quitarObligatoriosMapaSubesquemas(mapa map[string]any) map[string]any {
	copia := make(map[string]any, len(mapa))
	for nombre, valor := range mapa {
		if sub, ok := valor.(map[string]any); ok {
			copia[nombre] = quitarObligatoriosSubesquema(sub)
		} else {
			copia[nombre] = clonarValorJSON(valor)
		}
	}
	return copia
}

func quitarObligatoriosListaSubesquemas(lista []any) []any {
	copia := make([]any, len(lista))
	for i, valor := range lista {
		if sub, ok := valor.(map[string]any); ok {
			copia[i] = quitarObligatoriosSubesquema(sub)
		} else {
			copia[i] = clonarValorJSON(valor)
		}
	}
	return copia
}

func clonarValorJSON(valor any) any {
	switch v := valor.(type) {
	case map[string]any:
		copia := make(map[string]any, len(v))
		maps.Copy(copia, v)
		for k, elem := range copia {
			copia[k] = clonarValorJSON(elem)
		}
		return copia
	case []any:
		copia := make([]any, len(v))
		for i, elem := range v {
			copia[i] = clonarValorJSON(elem)
		}
		return copia
	default:
		return valor
	}
}
