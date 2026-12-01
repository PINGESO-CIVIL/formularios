// Package esquema compila y valida esquemas JSON Schema Draft 2020-12 y
// el contenido de las respuestas de formularios, devolviendo errores por campo en español.
package esquema

import (
	"errors"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// FormatoRUT identifica el formato personalizado para RUT chileno con dígito verificador.
const FormatoRUT = "rut"

// DefinicionFormato describe un formato personalizado registrado en el compilador.
type DefinicionFormato struct {
	Nombre      string
	Descripcion string
	Validar     func(any) error
}

// registroFormatos centraliza todos los formatos propios del motor en un único lugar.
var registroFormatos = []DefinicionFormato{
	{
		Nombre:      FormatoRUT,
		Descripcion: "RUT chileno con dígito verificador (ejemplo: 12345678-5).",
		Validar:     validarFormatoRUT,
	},
}

// FormatosRegistrados devuelve una copia de los formatos personalizados registrados.
func FormatosRegistrados() []DefinicionFormato {
	copia := make([]DefinicionFormato, len(registroFormatos))
	copy(copia, registroFormatos)
	return copia
}

// registrarFormatos registra todos los formatos propios en el compilador de JSON Schema.
func registrarFormatos(c *jsonschema.Compiler) {
	for _, formato := range registroFormatos {
		c.RegisterFormat(&jsonschema.Format{
			Name:     formato.Nombre,
			Validate: formato.Validar,
		})
	}
}

var errRUTInvalido = errors.New("Debe ser un RUT chileno válido con dígito verificador (ejemplo: 12345678-5).")

// validarFormatoRUT valida valores string para el formato personalizado "rut".
// Según JSON Schema, los formatos solo aplican a cadenas; otros tipos los valida "type".
func validarFormatoRUT(v any) error {
	texto, ok := v.(string)
	if !ok {
		return nil
	}
	return ValidarRUT(texto)
}

// ValidarRUT verifica que un RUT chileno cumpla la sintaxis (sin puntos o con separación
// chilena de miles y guion antes del DV) y que su dígito verificador coincida con módulo 11.
func ValidarRUT(rut string) error {
	cuerpo, dv, ok := separarPartesRUT(rut)
	if !ok {
		return errRUTInvalido
	}
	if calcularDigitoVerificadorRUT(cuerpo) != dv {
		return errRUTInvalido
	}
	return nil
}

// separarPartesRUT extrae los dígitos del cuerpo y el dígito verificador en mayúscula.
// Acepta formato canónico ("12345678-5", "7654321-K") y con puntos de miles ("12.345.678-5").
func separarPartesRUT(rut string) (string, byte, bool) {
	cuerpoCrudo, dvTexto, tieneGuion := strings.Cut(rut, "-")
	if !tieneGuion || len(dvTexto) != 1 || strings.Contains(dvTexto, "-") {
		return "", 0, false
	}
	dv := dvTexto[0]
	if dv == 'k' {
		dv = 'K'
	}
	if (dv < '0' || dv > '9') && dv != 'K' {
		return "", 0, false
	}

	cuerpo, ok := normalizarCuerpoRUT(cuerpoCrudo)
	if !ok {
		return "", 0, false
	}
	return cuerpo, dv, true
}

func normalizarCuerpoRUT(cuerpoCrudo string) (string, bool) {
	if cuerpoCrudo == "" {
		return "", false
	}
	var digitos string
	if strings.Contains(cuerpoCrudo, ".") {
		grupos := strings.Split(cuerpoCrudo, ".")
		if len(grupos) < 2 || len(grupos) > 3 {
			return "", false
		}
		if len(grupos[0]) < 1 || len(grupos[0]) > 3 || !soloDigitosASCII(grupos[0]) {
			return "", false
		}
		for _, g := range grupos[1:] {
			if len(g) != 3 || !soloDigitosASCII(g) {
				return "", false
			}
		}
		digitos = strings.Join(grupos, "")
	} else {
		if !soloDigitosASCII(cuerpoCrudo) {
			return "", false
		}
		digitos = cuerpoCrudo
	}

	// Un RUT válido tiene entre 1 y 8 dígitos en el cuerpo y no comienza en cero.
	if len(digitos) < 1 || len(digitos) > 8 || digitos[0] == '0' {
		return "", false
	}
	return digitos, true
}

func soloDigitosASCII(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// calcularDigitoVerificadorRUT aplica el algoritmo chileno módulo 11 (factores 2..7).
func calcularDigitoVerificadorRUT(cuerpo string) byte {
	suma := 0
	factor := 2
	for i := len(cuerpo) - 1; i >= 0; i-- {
		suma += int(cuerpo[i]-'0') * factor
		factor++
		if factor > 7 {
			factor = 2
		}
	}
	resto := 11 - (suma % 11)
	switch resto {
	case 11:
		return '0'
	case 10:
		return 'K'
	default:
		return byte('0' + resto)
	}
}
