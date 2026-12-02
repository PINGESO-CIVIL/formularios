package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

// Validación de esquemas y contenido con JSON Schema 2020-12 (issue #10, RN-FOR-06,
// RN-FOR-08, ADR-0006). No conoce HTTP: devuelve *ErrorValidacion con errores por campo.

// Límites del esquema de un formulario (RN-FOR-08, MF-28). El cuerpo HTTP ya está
// limitado a 256 KiB; estos límites evitan esquemas patológicos dentro de ese tamaño.
const (
	maxProfundidadEsquema = 16   // niveles de anidación del documento JSON del esquema
	maxNodosEsquema       = 5000 // objetos, listas y valores del documento del esquema
	urlEsquemaFormulario  = "https://formularios.invalid/esquema.json"
	urlMetaEsquema2020    = "https://json-schema.org/draft/2020-12/schema"
)

// ModoValidacion indica cuánto se exige al validar el contenido de una respuesta.
type ModoValidacion int

const (
	// ValidacionParcial es para borradores: se validan tipos, largos y formatos de lo que
	// viene, pero los campos obligatorios pueden faltar.
	ValidacionParcial ModoValidacion = iota
	// ValidacionCompleta es para el envío: además se exigen los campos obligatorios.
	ValidacionCompleta
)

// EsquemaCompilado es un esquema de formulario ya validado, listo para validar respuestas.
type EsquemaCompilado struct {
	esquema *jsonschema.Schema
}

// errCargaExternaProhibida se usa para cualquier $ref que no esté dentro del mismo esquema.
var errCargaExternaProhibida = errors.New("carga de esquemas externos prohibida")

// cargadorSinRed rechaza toda referencia externa: un esquema no puede pedir que el
// servidor descargue o lea otros documentos (SSRF, lectura de archivos; MF-28).
type cargadorSinRed struct{}

func (cargadorSinRed) Load(string) (any, error) { return nil, errCargaExternaProhibida }

// CompilarEsquema valida que esquema sea un JSON Schema 2020-12 válido para un formulario
// (raíz objeto, límites de tamaño y profundidad, sin referencias externas) y lo compila.
// Los errores llevan punteros desde /esquema.
func CompilarEsquema(esquema map[string]any) (*EsquemaCompilado, error) {
	if err := validarEsquemaBasico(esquema); err != nil {
		return nil, err
	}
	invalido := func(puntero, mensaje string) error {
		return &ErrorValidacion{
			Detalle: "El esquema del formulario no es válido.",
			Errores: []ErrorCampo{{Puntero: puntero, Mensaje: mensaje}},
		}
	}
	if ms, ok := esquema["$schema"]; ok && ms != urlMetaEsquema2020 && ms != urlMetaEsquema2020+"#" {
		return nil, invalido("/esquema/$schema", "El esquema debe usar JSON Schema 2020-12 ("+urlMetaEsquema2020+").")
	}
	profundidad, nodos := medirDocumento(esquema, 1)
	if profundidad > maxProfundidadEsquema {
		return nil, invalido("/esquema",
			fmt.Sprintf("El esquema no puede tener más de %d niveles de anidación.", maxProfundidadEsquema))
	}
	if nodos > maxNodosEsquema {
		return nil, invalido("/esquema",
			fmt.Sprintf("El esquema es demasiado grande: como máximo %d elementos.", maxNodosEsquema))
	}

	documento, err := aDocumentoJSON(esquema)
	if err != nil {
		return nil, invalido("/esquema", "El esquema no es un documento JSON válido.")
	}
	compilador := jsonschema.NewCompiler()
	compilador.DefaultDraft(jsonschema.Draft2020)
	compilador.UseLoader(cargadorSinRed{})
	compilador.AssertFormat()
	for _, f := range formatosPropios {
		compilador.RegisterFormat(f)
	}
	if err := compilador.AddResource(urlEsquemaFormulario, documento); err != nil {
		return nil, invalido("/esquema", "El esquema no es un documento JSON válido.")
	}
	compilado, err := compilador.Compile(urlEsquemaFormulario)
	if err != nil {
		return nil, traducirErrorCompilacion(err)
	}
	return &EsquemaCompilado{esquema: compilado}, nil
}

// validarEsquema compila el esquema solo para validarlo (crear, editar y publicar versiones).
func validarEsquema(esquema map[string]any) error {
	_, err := CompilarEsquema(esquema)
	return err
}

// Validar revisa datos contra el esquema. En modo parcial no exige los campos
// obligatorios. Los errores llevan punteros desde /datos y nunca repiten el valor
// enviado, porque el contenido de una respuesta puede ser sensible (RN-FOR-10).
func (e *EsquemaCompilado) Validar(datos map[string]any, modo ModoValidacion) error {
	if datos == nil {
		datos = map[string]any{}
	}
	documento, err := aDocumentoJSON(datos)
	if err != nil {
		return &ErrorValidacion{
			Detalle: "Los datos de la respuesta no cumplen el esquema del formulario.",
			Errores: []ErrorCampo{{Puntero: "/datos", Mensaje: "Los datos no son un objeto JSON válido."}},
		}
	}
	err = e.esquema.Validate(documento)
	var errValidacion *jsonschema.ValidationError
	if err == nil || !errors.As(err, &errValidacion) {
		return err
	}
	errores := erroresPorCampo(errValidacion, "/datos", modo)
	if len(errores) == 0 {
		return nil // en modo parcial solo faltaban campos obligatorios
	}
	return &ErrorValidacion{
		Detalle: "Los datos de la respuesta no cumplen el esquema del formulario.",
		Errores: errores,
	}
}

// ValidarDatos compila esquema y valida datos en un paso. Pensado para respuestas
// (issue #11): borrador en modo parcial y envío en modo completo.
func ValidarDatos(esquema, datos map[string]any, modo ModoValidacion) error {
	compilado, err := CompilarEsquema(esquema)
	if err != nil {
		// El esquema ya se validó al publicar; si falla aquí es un error interno (500), no
		// un error de quien responde: por eso no se envuelve el *ErrorValidacion.
		return fmt.Errorf("esquema de la versión inválido: %v", err)
	}
	return compilado.Validar(datos, modo)
}

// traducirErrorCompilacion convierte un error del compilador en errores por campo de
// /esquema.
func traducirErrorCompilacion(err error) error {
	errores := []ErrorCampo{{Puntero: "/esquema", Mensaje: "El esquema no es un JSON Schema 2020-12 válido."}}
	var (
		errMeta       *jsonschema.SchemaValidationError
		errValidacion *jsonschema.ValidationError
		errCarga      *jsonschema.LoadURLError
		errEsquema    *jsonschema.UnsupportedURLSchemeError
		errRegex      *jsonschema.InvalidRegexError
	)
	switch {
	case errors.As(err, &errCarga), errors.As(err, &errEsquema), errors.Is(err, errCargaExternaProhibida):
		errores = []ErrorCampo{{Puntero: "/esquema", Mensaje: "Las referencias ($ref) solo pueden apuntar a definiciones del mismo esquema."}}
	case errors.As(err, &errRegex):
		errores = []ErrorCampo{{Puntero: "/esquema", Mensaje: "El esquema contiene una expresión regular inválida."}}
	case errors.As(err, &errMeta) && errors.As(errMeta.Err, &errValidacion):
		if porCampo := erroresPorCampo(errValidacion, "/esquema", ValidacionCompleta); len(porCampo) > 0 {
			errores = porCampo
		}
	}
	return &ErrorValidacion{Detalle: "El esquema del formulario no es válido.", Errores: errores}
}

// erroresPorCampo recorre las hojas del árbol de errores y arma un error por campo con
// mensaje en español, ordenado por puntero y sin repetidos.
func erroresPorCampo(raiz *jsonschema.ValidationError, base string, modo ModoValidacion) []ErrorCampo {
	vistos := map[string]bool{}
	var errores []ErrorCampo
	agregar := func(puntero, mensaje string) {
		clave := puntero + "\x00" + mensaje
		if !vistos[clave] {
			vistos[clave] = true
			errores = append(errores, ErrorCampo{Puntero: puntero, Mensaje: mensaje})
		}
	}
	var recorrer func(e *jsonschema.ValidationError)
	recorrer = func(e *jsonschema.ValidationError) {
		if len(e.Causes) > 0 {
			for _, c := range e.Causes {
				recorrer(c)
			}
			return
		}
		puntero := base + punteroJSON(e.InstanceLocation)
		switch k := e.ErrorKind.(type) {
		case *kind.Required:
			if modo == ValidacionParcial {
				return
			}
			for _, campo := range k.Missing {
				agregar(puntero+"/"+escaparPuntero(campo), "Este campo es obligatorio.")
			}
		case *kind.DependentRequired:
			if modo == ValidacionParcial {
				return
			}
			for _, campo := range k.Missing {
				agregar(puntero+"/"+escaparPuntero(campo), "Este campo es obligatorio cuando se completa "+k.Prop+".")
			}
		case *kind.AdditionalProperties:
			for _, campo := range k.Properties {
				agregar(puntero+"/"+escaparPuntero(campo), "Este campo no está permitido en el formulario.")
			}
		default:
			agregar(puntero, mensajeError(e.ErrorKind))
		}
	}
	recorrer(raiz)
	sort.SliceStable(errores, func(i, j int) bool { return errores[i].Puntero < errores[j].Puntero })
	return errores
}

// mensajeError traduce una regla incumplida a un mensaje en español para quien llena
// el formulario.
func mensajeError(k jsonschema.ErrorKind) string {
	switch k := k.(type) {
	case *kind.Type:
		tipos := make([]string, 0, len(k.Want))
		for _, t := range k.Want {
			tipos = append(tipos, nombreTipo(t))
		}
		return "Debe ser " + strings.Join(tipos, " o ") + "."
	case *kind.MinLength:
		return fmt.Sprintf("Debe tener al menos %d caracteres.", k.Want)
	case *kind.MaxLength:
		return fmt.Sprintf("Debe tener como máximo %d caracteres.", k.Want)
	case *kind.Minimum:
		return "Debe ser mayor o igual a " + numero(k.Want) + "."
	case *kind.Maximum:
		return "Debe ser menor o igual a " + numero(k.Want) + "."
	case *kind.ExclusiveMinimum:
		return "Debe ser mayor que " + numero(k.Want) + "."
	case *kind.ExclusiveMaximum:
		return "Debe ser menor que " + numero(k.Want) + "."
	case *kind.MultipleOf:
		return "Debe ser múltiplo de " + numero(k.Want) + "."
	case *kind.Enum:
		return "Debe ser uno de los valores permitidos."
	case *kind.Const:
		valor, _ := json.Marshal(k.Want)
		return "Debe tener el valor " + string(valor) + "."
	case *kind.Format:
		return mensajeFormato(k.Want)
	case *kind.Pattern:
		return "No tiene el formato esperado."
	case *kind.MinItems:
		return fmt.Sprintf("Debe tener al menos %d elementos.", k.Want)
	case *kind.MaxItems:
		return fmt.Sprintf("Debe tener como máximo %d elementos.", k.Want)
	case *kind.UniqueItems:
		return "No puede tener elementos repetidos."
	case *kind.MinProperties:
		return fmt.Sprintf("Debe tener al menos %d campos.", k.Want)
	case *kind.MaxProperties:
		return fmt.Sprintf("Debe tener como máximo %d campos.", k.Want)
	case *kind.FalseSchema:
		return "Este campo no está permitido."
	default:
		return "El valor no cumple el esquema del formulario."
	}
}

func mensajeFormato(formato string) string {
	switch formato {
	case "email":
		return "Debe ser un correo electrónico válido."
	case "date":
		return "Debe ser una fecha con formato AAAA-MM-DD."
	case "date-time":
		return "Debe ser una fecha y hora en formato RFC 3339."
	case "time":
		return "Debe ser una hora en formato RFC 3339."
	case "uri":
		return "Debe ser una URL válida."
	case "uuid":
		return "Debe ser un UUID válido."
	case "regex":
		return "Debe ser una expresión regular válida."
	case formatoRUT:
		return "Debe ser un RUT válido, con guion y dígito verificador (por ejemplo, 12.345.678-5)."
	default:
		return "No tiene el formato " + formato + "."
	}
}

func nombreTipo(t string) string {
	switch t {
	case "string":
		return "texto"
	case "integer":
		return "un número entero"
	case "number":
		return "un número"
	case "boolean":
		return "verdadero o falso"
	case "object":
		return "un objeto"
	case "array":
		return "una lista"
	case "null":
		return "nulo"
	default:
		return t
	}
}

func numero(r *big.Rat) string {
	if r == nil {
		return "?"
	}
	if r.IsInt() {
		return r.Num().String()
	}
	return strings.TrimRight(strings.TrimRight(r.FloatString(6), "0"), ".")
}

// punteroJSON arma un puntero RFC 6901 desde los segmentos de la instancia.
func punteroJSON(segmentos []string) string {
	var b strings.Builder
	for _, s := range segmentos {
		b.WriteString("/")
		b.WriteString(escaparPuntero(s))
	}
	return b.String()
}

func escaparPuntero(s string) string {
	return strings.NewReplacer("~", "~0", "/", "~1").Replace(s)
}

// aDocumentoJSON convierte un valor Go en el documento que espera la biblioteca (números
// exactos como json.Number), pasando por JSON.
func aDocumentoJSON(v any) (any, error) {
	crudo, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return jsonschema.UnmarshalJSON(bytes.NewReader(crudo))
}

// medirDocumento devuelve la profundidad máxima y la cantidad de elementos de un
// documento JSON decodificado.
func medirDocumento(v any, nivel int) (profundidad, nodos int) {
	profundidad, nodos = nivel, 1
	visitar := func(hijo any) {
		p, n := medirDocumento(hijo, nivel+1)
		profundidad = max(profundidad, p)
		nodos += n
	}
	switch x := v.(type) {
	case map[string]any:
		for _, hijo := range x {
			visitar(hijo)
		}
	case []any:
		for _, hijo := range x {
			visitar(hijo)
		}
	}
	return profundidad, nodos
}
