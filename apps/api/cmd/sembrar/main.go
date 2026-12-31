// El comando sembrar prepara un formulario nuevo en el entorno de integración.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/PINGESO-CIVIL/formularios/apps/api/internal/externos/usuariosroles"
	"github.com/google/uuid"
)

func main() {
	if err := sembrar(context.Background(), os.Getenv("INTEGRACION_API_URL"), os.Getenv("INTEGRACION_PT6_URL"), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func origenValido(valor string) bool {
	u, err := url.Parse(valor)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil && u.Path == "" && u.RawQuery == "" && u.Fragment == ""
}

type sesion struct {
	cliente                *http.Client
	base, solicitud, token string
}

func (s sesion) obtenerToken(ctx context.Context, base string) (string, error) {
	cliente, err := usuariosroles.NewClientWithResponses(base, usuariosroles.WithHTTPClient(s.cliente))
	if err != nil {
		return "", errors.New("URL de PT6 inválida")
	}
	permisos := []string{"formularios:administrar"}
	resp, err := cliente.EmitirTokenPruebaWithResponse(ctx, usuariosroles.SolicitudTokenPrueba{PermisosExtra: &permisos}, func(_ context.Context, r *http.Request) error {
		r.Header.Set("X-Request-Id", s.solicitud)
		return nil
	})
	if err != nil {
		return "", errors.New("PT6 no respondió correctamente al solicitar el token")
	}
	if resp.JSON200 == nil || strings.TrimSpace(resp.JSON200.Token) == "" {
		return "", fmt.Errorf("PT6 no emitió un token válido (HTTP %d), verifica API_ENV=dev", resp.StatusCode())
	}
	return resp.JSON200.Token, nil
}

type recurso struct {
	ID           uuid.UUID `json:"id"`
	Estado       string    `json:"estado"`
	FormularioID uuid.UUID `json:"formulario_id"`
}

func (s sesion) crear(ctx context.Context, ruta, cuerpo string, esperado int) (recurso, error) {
	var dato recurso
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.base+ruta, strings.NewReader(cuerpo))
	if err != nil {
		return dato, errors.New("URL de Formularios inválida")
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("X-Request-Id", s.solicitud)
	if cuerpo != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := s.cliente.Do(req)
	if err != nil {
		return dato, fmt.Errorf("POST %s sin respuesta, revisa el estado antes de repetir", ruta)
	}
	defer resp.Body.Close()
	if resp.StatusCode != esperado {
		return dato, fmt.Errorf("POST %s devolvió HTTP %d", ruta, resp.StatusCode)
	}
	if json.NewDecoder(resp.Body).Decode(&dato) != nil || dato.ID == uuid.Nil {
		return dato, fmt.Errorf("respuesta inválida en POST %s", ruta)
	}
	return dato, nil
}

const borrador = `{
 "esquema":{"type":"object","properties":{"comentario":{"type":"string","title":"Comentario","minLength":1,"maxLength":250}},"required":["comentario"]},
 "esquema_ui":{"orden":["comentario"]}
}`

func sembrar(ctx context.Context, base, pt6 string, salida io.Writer) error {
	base, pt6 = strings.TrimRight(base, "/"), strings.TrimRight(pt6, "/")
	if !origenValido(base) || !origenValido(pt6) {
		return errors.New("define INTEGRACION_API_URL e INTEGRACION_PT6_URL con http o https, sin rutas ni credenciales")
	}
	s := sesion{
		base:      base,
		solicitud: uuid.NewString(),
		cliente: &http.Client{
			Timeout:       5 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
	fmt.Fprintf(salida, "request_id=%s\n", s.solicitud)
	token, err := s.obtenerToken(ctx, pt6)
	if err != nil {
		return err
	}
	s.token = token
	formulario, err := s.crear(ctx, "/api/formularios", fmt.Sprintf(`{"nombre":"Demo Hito 3 %s","categoria":"encuesta"}`, s.solicitud), http.StatusCreated)
	if err != nil {
		return err
	}
	fmt.Fprintf(salida, "formulario_id=%s\n", formulario.ID)
	ruta := "/api/formularios/" + formulario.ID.String() + "/versiones"
	version, err := s.crear(ctx, ruta, borrador, http.StatusCreated)
	if err != nil {
		return err
	}
	if version.Estado != "borrador" || version.FormularioID != formulario.ID {
		return errors.New("la API no confirmó el borrador del formulario")
	}
	fmt.Fprintf(salida, "version_id=%s\n", version.ID)
	publicada, err := s.crear(ctx, ruta+"/"+version.ID.String()+"/publicar", "", http.StatusOK)
	if err != nil {
		return err
	}
	if publicada.ID != version.ID || publicada.FormularioID != formulario.ID || publicada.Estado != "publicada" {
		return errors.New("la API no confirmó la publicación de la versión solicitada")
	}
	fmt.Fprintln(salida, "estado=publicada")
	return nil
}
