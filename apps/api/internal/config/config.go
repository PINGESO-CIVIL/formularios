// Package config carga y valida la configuración del servicio desde variables de entorno
// (DAS §5). Si falta una variable obligatoria o tiene un formato inválido, el proceso
// debe terminar antes de atender tráfico (MF-02).
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Ambiente es el valor de API_ENV.
type Ambiente string

const (
	AmbienteDev  Ambiente = "dev"
	AmbienteTest Ambiente = "test"
	AmbienteProd Ambiente = "prod"
)

// Configuracion reúne las variables de entorno que necesita el servicio.
type Configuracion struct {
	Puerto      string   // API_PORT: puerto interno del contenedor (8080)
	Ambiente    Ambiente // API_ENV: dev, test o prod
	DatabaseURL string   // DATABASE_URL: conexión a la base propia
	AuthJWKSURL string   // AUTH_JWKS_URL: llaves públicas de usuarios-roles
	FrontendURL string   // FRONTEND_URL: origen del frontend
	ZonaHoraria string   // TZ: America/Santiago
}

// Cargar lee la configuración con os.Getenv.
func Cargar() (Configuracion, error) { return CargarDesde(os.Getenv) }

// CargarDesde lee la configuración usando leer y devuelve un único error que nombra
// cada variable faltante o inválida.
func CargarDesde(leer func(string) string) (Configuracion, error) {
	valor := func(nombre string) string { return strings.TrimSpace(leer(nombre)) }
	cfg := Configuracion{
		Puerto:      valor("API_PORT"),
		Ambiente:    Ambiente(valor("API_ENV")),
		DatabaseURL: valor("DATABASE_URL"),
		AuthJWKSURL: valor("AUTH_JWKS_URL"),
		FrontendURL: valor("FRONTEND_URL"),
		ZonaHoraria: valor("TZ"),
	}

	var faltantes []string
	for _, v := range []struct{ nombre, valor string }{
		{"API_PORT", cfg.Puerto},
		{"API_ENV", string(cfg.Ambiente)},
		{"DATABASE_URL", cfg.DatabaseURL},
		{"AUTH_JWKS_URL", cfg.AuthJWKSURL},
		{"FRONTEND_URL", cfg.FrontendURL},
		{"TZ", cfg.ZonaHoraria},
	} {
		if v.valor == "" {
			faltantes = append(faltantes, v.nombre)
		}
	}
	if len(faltantes) > 0 {
		return Configuracion{}, fmt.Errorf("faltan variables de entorno obligatorias: %s",
			strings.Join(faltantes, ", "))
	}

	var errs []error
	if p, err := strconv.Atoi(cfg.Puerto); err != nil || p < 1 || p > 65535 {
		errs = append(errs, errors.New("API_PORT debe ser un número de puerto válido"))
	}
	switch cfg.Ambiente {
	case AmbienteDev, AmbienteTest, AmbienteProd:
	default:
		errs = append(errs, errors.New("API_ENV debe ser dev, test o prod"))
	}
	if u, err := url.Parse(cfg.DatabaseURL); err != nil ||
		(u.Scheme != "postgres" && u.Scheme != "postgresql") {
		errs = append(errs, errors.New("DATABASE_URL debe ser una URL postgres:// válida"))
	}
	if !esURLHTTP(cfg.AuthJWKSURL) {
		errs = append(errs, errors.New("AUTH_JWKS_URL debe ser una URL http o https"))
	}
	if !esURLHTTP(cfg.FrontendURL) {
		errs = append(errs, errors.New("FRONTEND_URL debe ser una URL http o https"))
	}
	if _, err := time.LoadLocation(cfg.ZonaHoraria); err != nil {
		errs = append(errs, errors.New("TZ debe ser una zona horaria IANA válida"))
	}
	if len(errs) > 0 {
		return Configuracion{}, errors.Join(errs...)
	}
	return cfg, nil
}

// PublicaDocs indica si se montan /api/docs y /api/openapi: nunca en prod (MF-05).
func (c Configuracion) PublicaDocs() bool { return c.Ambiente != AmbienteProd }

// esURLHTTP indica si valor es una URL absoluta con esquema http o https.
func esURLHTTP(valor string) bool {
	u, err := url.Parse(valor)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}
