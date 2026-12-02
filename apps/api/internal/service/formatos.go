package service

import (
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// Formatos propios del motor de formularios, registrados en un solo lugar (issue #10).
// Se usan en el esquema con "format": "<nombre>" y se validan como aserción. Los
// formatos estándar de JSON Schema (email, date, date-time, uri, uuid...) ya los trae
// la biblioteca.

// formatoRUT es el RUT chileno con dígito verificador: "12.345.678-5" o "12345678-5".
const formatoRUT = "rut"

var formatosPropios = []*jsonschema.Format{
	{Name: formatoRUT, Validate: validarFormatoRUT},
}

var patronRUT = regexp.MustCompile(`^(\d{1,3}(\.\d{3})*|\d{1,8})-[\dkK]$`)

var errRUTInvalido = errors.New("RUT inválido")

// validarFormatoRUT acepta el RUT con o sin puntos de miles, siempre con guion, y
// verifica el dígito verificador (módulo 11). Como todo formato de JSON Schema, solo
// se aplica a textos: otros tipos los valida "type".
func validarFormatoRUT(v any) error {
	texto, ok := v.(string)
	if !ok {
		return nil
	}
	if !patronRUT.MatchString(texto) {
		return errRUTInvalido
	}
	partes := strings.SplitN(strings.ReplaceAll(texto, ".", ""), "-", 2)
	cuerpo, err := strconv.Atoi(partes[0])
	if err != nil || cuerpo == 0 {
		return errRUTInvalido
	}
	if !strings.EqualFold(digitoVerificadorRUT(cuerpo), partes[1]) {
		return errRUTInvalido
	}
	return nil
}

// digitoVerificadorRUT calcula el dígito verificador con el algoritmo de módulo 11.
func digitoVerificadorRUT(cuerpo int) string {
	suma, factor := 0, 2
	for ; cuerpo > 0; cuerpo /= 10 {
		suma += (cuerpo % 10) * factor
		factor++
		if factor > 7 {
			factor = 2
		}
	}
	switch resto := 11 - suma%11; resto {
	case 11:
		return "0"
	case 10:
		return "K"
	default:
		return strconv.Itoa(resto)
	}
}
