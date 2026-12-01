package esquema

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

// punteroJSON construye un puntero JSON RFC 6901 a partir de un prefijo y segmentos.
func punteroJSON(prefijo string, segmentos ...string) string {
	var b strings.Builder
	b.WriteString(prefijo)
	for _, seg := range segmentos {
		b.WriteByte('/')
		seg = strings.ReplaceAll(seg, "~", "~0")
		seg = strings.ReplaceAll(seg, "/", "~1")
		b.WriteString(seg)
	}
	return b.String()
}

// traducirErrorCompilacion convierte errores del compilador Draft 2020-12 en errores por campo
// en español, sin exponer rutas ni detalles internos (MF-41).
func traducirErrorCompilacion(err error) *ErrorValidacion {
	const detalle = "El esquema del formulario no es válido."

	if errors.Is(err, errReferenciaExternaProhibida) {
		return &ErrorValidacion{
			Detalle: detalle,
			Errores: []ErrorCampo{{
				Puntero: "/esquema",
				Mensaje: "No se permiten referencias externas ($ref remoto); solo se admiten referencias internas (#/...).",
			}},
		}
	}

	var errMeta *jsonschema.SchemaValidationError
	if errors.As(err, &errMeta) {
		var verr *jsonschema.ValidationError
		if errors.As(errMeta.Err, &verr) {
			errores := ordenarYDepurar(traducirErrorValidacion(verr, "/esquema", true))
			if len(errores) > 0 {
				return &ErrorValidacion{Detalle: detalle, Errores: errores}
			}
		}
		return &ErrorValidacion{
			Detalle: detalle,
			Errores: []ErrorCampo{{
				Puntero: "/esquema",
				Mensaje: "El esquema no cumple el meta-esquema JSON Schema Draft 2020-12.",
			}},
		}
	}

	var (
		errLoad    *jsonschema.LoadURLError
		errScheme  *jsonschema.UnsupportedURLSchemeError
		errRegex   *jsonschema.InvalidRegexError
		errPtr     *jsonschema.JSONPointerNotFoundError
		errBadPtr  *jsonschema.InvalidJsonPointerError
		errAnchor  *jsonschema.AnchorNotFoundError
		errDraft   *jsonschema.UnsupportedDraftError
		errMetaURL *jsonschema.InvalidMetaSchemaURLError
		errMetaMis *jsonschema.MetaSchemaMismatchError
		errMetaCyc *jsonschema.MetaSchemaCycleError
	)

	switch {
	case errors.As(err, &errLoad), errors.As(err, &errScheme):
		return &ErrorValidacion{
			Detalle: detalle,
			Errores: []ErrorCampo{{
				Puntero: "/esquema",
				Mensaje: "No se permiten referencias externas ($ref remoto); solo se admiten referencias internas (#/...).",
			}},
		}
	case errors.As(err, &errRegex):
		return &ErrorValidacion{
			Detalle: detalle,
			Errores: []ErrorCampo{{
				Puntero: "/esquema",
				Mensaje: "El esquema contiene una expresión regular inválida en pattern.",
			}},
		}
	case errors.As(err, &errPtr), errors.As(err, &errBadPtr), errors.As(err, &errAnchor):
		return &ErrorValidacion{
			Detalle: detalle,
			Errores: []ErrorCampo{{
				Puntero: "/esquema",
				Mensaje: "El esquema contiene una referencia interna ($ref) que no existe o es inválida.",
			}},
		}
	case errors.As(err, &errDraft), errors.As(err, &errMetaURL), errors.As(err, &errMetaMis), errors.As(err, &errMetaCyc):
		return &ErrorValidacion{
			Detalle: detalle,
			Errores: []ErrorCampo{{
				Puntero: "/esquema/$schema",
				Mensaje: fmt.Sprintf("El esquema debe declarar JSON Schema Draft 2020-12 (%s).", URIDraft202012),
			}},
		}
	default:
		return &ErrorValidacion{
			Detalle: detalle,
			Errores: []ErrorCampo{{
				Puntero: "/esquema",
				Mensaje: "El esquema no es un JSON Schema Draft 2020-12 válido.",
			}},
		}
	}
}

// traducirErrorValidacion recorre el árbol de ValidationError y produce errores planos en español.
func traducirErrorValidacion(verr *jsonschema.ValidationError, prefijo string, esEsquema bool) []ErrorCampo {
	if verr == nil {
		return nil
	}

	// Los nodos contenedores delegan el detalle a sus causas cuando existen.
	if len(verr.Causes) > 0 && esContenedorError(verr.ErrorKind) {
		var acumulado []ErrorCampo
		for _, causa := range verr.Causes {
			acumulado = append(acumulado, traducirErrorValidacion(causa, prefijo, esEsquema)...)
		}
		if len(acumulado) > 0 {
			return acumulado
		}
	}

	return traducirHojaError(verr, prefijo, esEsquema)
}

func esContenedorError(k jsonschema.ErrorKind) bool {
	switch k.(type) {
	case *kind.Schema, *kind.Group, *kind.Reference, *kind.AllOf:
		return true
	default:
		return false
	}
}

func traducirHojaError(verr *jsonschema.ValidationError, prefijo string, esEsquema bool) []ErrorCampo {
	loc := verr.InstanceLocation
	puntero := punteroJSON(prefijo, loc...)

	switch k := verr.ErrorKind.(type) {
	case *kind.Required:
		return traducirRequired(prefijo, loc, k.Missing, esEsquema)
	case *kind.DependentRequired:
		return traducirDependentRequired(prefijo, loc, k.Prop, k.Missing)
	case *kind.AdditionalProperties:
		return traducirAdditionalProperties(prefijo, loc, k.Properties)
	case *kind.Type:
		return []ErrorCampo{{Puntero: puntero, Mensaje: mensajeTipo(k.Want)}}
	case *kind.Minimum:
		return []ErrorCampo{{Puntero: puntero, Mensaje: fmt.Sprintf("Debe ser mayor o igual a %s.", formatearRacional(k.Want))}}
	case *kind.Maximum:
		return []ErrorCampo{{Puntero: puntero, Mensaje: fmt.Sprintf("Debe ser menor o igual a %s.", formatearRacional(k.Want))}}
	case *kind.ExclusiveMinimum:
		return []ErrorCampo{{Puntero: puntero, Mensaje: fmt.Sprintf("Debe ser mayor que %s.", formatearRacional(k.Want))}}
	case *kind.ExclusiveMaximum:
		return []ErrorCampo{{Puntero: puntero, Mensaje: fmt.Sprintf("Debe ser menor que %s.", formatearRacional(k.Want))}}
	case *kind.MultipleOf:
		return []ErrorCampo{{Puntero: puntero, Mensaje: fmt.Sprintf("Debe ser múltiplo de %s.", formatearRacional(k.Want))}}
	case *kind.MinLength:
		return []ErrorCampo{{Puntero: puntero, Mensaje: fmt.Sprintf("Debe tener al menos %d caracteres.", k.Want)}}
	case *kind.MaxLength:
		return []ErrorCampo{{Puntero: puntero, Mensaje: fmt.Sprintf("Debe tener como máximo %d caracteres.", k.Want)}}
	case *kind.Pattern:
		return []ErrorCampo{{Puntero: puntero, Mensaje: "No cumple el patrón de formato esperado."}}
	case *kind.Format:
		return []ErrorCampo{{Puntero: puntero, Mensaje: mensajeFormato(k)}}
	case *kind.Enum:
		return []ErrorCampo{{Puntero: puntero, Mensaje: mensajeEnum(k.Want)}}
	case *kind.Const:
		return []ErrorCampo{{Puntero: puntero, Mensaje: mensajeConst(k.Want)}}
	case *kind.MinItems:
		return []ErrorCampo{{Puntero: puntero, Mensaje: fmt.Sprintf("Debe incluir al menos %d elementos.", k.Want)}}
	case *kind.MaxItems:
		return []ErrorCampo{{Puntero: puntero, Mensaje: fmt.Sprintf("Debe incluir como máximo %d elementos.", k.Want)}}
	case *kind.UniqueItems:
		return []ErrorCampo{{Puntero: puntero, Mensaje: "No se permiten elementos duplicados."}}
	case *kind.MinProperties:
		return []ErrorCampo{{Puntero: puntero, Mensaje: fmt.Sprintf("Debe contener al menos %d propiedades.", k.Want)}}
	case *kind.MaxProperties:
		return []ErrorCampo{{Puntero: puntero, Mensaje: fmt.Sprintf("Debe contener como máximo %d propiedades.", k.Want)}}
	case *kind.PropertyNames:
		return []ErrorCampo{{Puntero: puntero, Mensaje: fmt.Sprintf("El nombre de propiedad %q no es válido.", k.Property)}}
	case *kind.Contains, *kind.MinContains:
		return []ErrorCampo{{Puntero: puntero, Mensaje: "La lista no contiene los elementos requeridos."}}
	case *kind.MaxContains:
		return []ErrorCampo{{Puntero: puntero, Mensaje: fmt.Sprintf("La lista excede el máximo de %d elementos coincidentes.", k.Want)}}
	case *kind.FalseSchema:
		return []ErrorCampo{{Puntero: puntero, Mensaje: "Este campo no está permitido."}}
	case *kind.Not:
		return []ErrorCampo{{Puntero: puntero, Mensaje: "El valor no cumple la restricción definida."}}
	case *kind.OneOf:
		if len(k.Subschemas) > 1 {
			return []ErrorCampo{{Puntero: puntero, Mensaje: "El valor coincide con más de una alternativa excluyente."}}
		}
		return []ErrorCampo{{Puntero: puntero, Mensaje: "El valor no cumple ninguna de las alternativas válidas."}}
	case *kind.AnyOf:
		return []ErrorCampo{{Puntero: puntero, Mensaje: "El valor no cumple ninguna de las opciones permitidas."}}
	case *kind.RefCycle:
		return []ErrorCampo{{Puntero: puntero, Mensaje: "El esquema contiene una referencia circular inválida."}}
	default:
		if esEsquema {
			return []ErrorCampo{{Puntero: puntero, Mensaje: "La definición del esquema en esta ubicación no es válida."}}
		}
		return []ErrorCampo{{Puntero: puntero, Mensaje: "El valor no cumple las reglas del esquema."}}
	}
}

func traducirRequired(prefijo string, loc, faltantes []string, esEsquema bool) []ErrorCampo {
	errores := make([]ErrorCampo, 0, len(faltantes))
	for _, campo := range faltantes {
		ruta := append(append([]string(nil), loc...), campo)
		mensaje := "Este campo es obligatorio."
		if esEsquema {
			mensaje = fmt.Sprintf("Falta la propiedad obligatoria %q en el esquema.", campo)
		}
		errores = append(errores, ErrorCampo{
			Puntero: punteroJSON(prefijo, ruta...),
			Mensaje: mensaje,
		})
	}
	return errores
}

func traducirDependentRequired(prefijo string, loc []string, disparador string, faltantes []string) []ErrorCampo {
	errores := make([]ErrorCampo, 0, len(faltantes))
	for _, campo := range faltantes {
		ruta := append(append([]string(nil), loc...), campo)
		errores = append(errores, ErrorCampo{
			Puntero: punteroJSON(prefijo, ruta...),
			Mensaje: fmt.Sprintf("Este campo es obligatorio cuando se informa %q.", disparador),
		})
	}
	return errores
}

func traducirAdditionalProperties(prefijo string, loc, propiedades []string) []ErrorCampo {
	errores := make([]ErrorCampo, 0, len(propiedades))
	for _, prop := range propiedades {
		ruta := append(append([]string(nil), loc...), prop)
		errores = append(errores, ErrorCampo{
			Puntero: punteroJSON(prefijo, ruta...),
			Mensaje: "Este campo no está permitido por el esquema.",
		})
	}
	return errores
}

func mensajeTipo(esperados []string) string {
	traducidos := make([]string, 0, len(esperados))
	for _, t := range esperados {
		traducidos = append(traducidos, nombreTipoEspanol(t))
	}
	if len(traducidos) == 1 {
		return fmt.Sprintf("Debe ser de tipo %s.", traducidos[0])
	}
	return fmt.Sprintf("Debe ser uno de los tipos: %s.", strings.Join(traducidos, ", "))
}

func nombreTipoEspanol(tipo string) string {
	switch tipo {
	case "string":
		return "texto"
	case "integer":
		return "número entero"
	case "number":
		return "número"
	case "boolean":
		return "booleano"
	case "array":
		return "lista"
	case "object":
		return "objeto"
	case "null":
		return "nulo"
	default:
		return tipo
	}
}

func mensajeFormato(k *kind.Format) string {
	switch k.Want {
	case FormatoRUT:
		if k.Err != nil {
			return k.Err.Error()
		}
		return errRUTInvalido.Error()
	case "email":
		return "Debe tener un formato de correo electrónico válido."
	case "date":
		return "Debe ser una fecha válida en formato AAAA-MM-DD."
	case "date-time":
		return "Debe ser una fecha y hora válida en formato RFC 3339."
	case "time":
		return "Debe ser una hora válida en formato HH:MM:SS."
	case "uuid":
		return "Debe ser un identificador UUID válido."
	case "uri", "iri":
		return "Debe ser una URL válida."
	case "ipv4", "ipv6":
		return fmt.Sprintf("Debe ser una dirección %s válida.", strings.ToUpper(k.Want))
	default:
		return fmt.Sprintf("Debe cumplir el formato %q.", k.Want)
	}
}

func mensajeEnum(valores []any) string {
	const maxMostrar = 6
	if len(valores) == 0 || len(valores) > maxMostrar {
		return "Debe ser uno de los valores permitidos."
	}
	partes := make([]string, 0, len(valores))
	for _, v := range valores {
		switch v.(type) {
		case map[string]any, []any:
			return "Debe ser uno de los valores permitidos."
		default:
			partes = append(partes, fmt.Sprintf("%v", v))
		}
	}
	return fmt.Sprintf("Debe ser uno de los valores permitidos: %s.", strings.Join(partes, ", "))
}

func mensajeConst(esperado any) string {
	switch v := esperado.(type) {
	case bool:
		if v {
			return "Debe estar marcado como verdadero."
		}
		return "Debe estar marcado como falso."
	case map[string]any, []any:
		return "No coincide con el valor constante requerido."
	default:
		return fmt.Sprintf("Debe tener el valor exacto %v.", v)
	}
}

func formatearRacional(r *big.Rat) string {
	if r == nil {
		return "0"
	}
	if r.IsInt() {
		return r.Num().String()
	}
	f, _ := r.Float64()
	return fmt.Sprintf("%g", f)
}

func ordenarYDepurar(errores []ErrorCampo) []ErrorCampo {
	if len(errores) <= 1 {
		return errores
	}
	slices.SortFunc(errores, func(a, b ErrorCampo) int {
		if c := strings.Compare(a.Puntero, b.Puntero); c != 0 {
			return c
		}
		return strings.Compare(a.Mensaje, b.Mensaje)
	})
	return slices.CompactFunc(errores, func(a, b ErrorCampo) bool {
		return a.Puntero == b.Puntero && a.Mensaje == b.Mensaje
	})
}
