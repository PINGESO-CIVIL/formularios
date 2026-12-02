package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/MicahParks/jwkset"
	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	emisorPT6          = "pingeso-identidad"
	audienciaPT6       = "pingeso"
	tiempoLimiteJWKS   = 5 * time.Second
	vigenciaLlavesJWKS = 5 * time.Minute
	pausaRecargaJWKS   = 5 * time.Second
)

var errCredencialInvalida = errors.New("credencial inválida")

type claimsPT6 struct {
	jwt.RegisteredClaims
	Permisos []string `json:"permisos"`
}

type autenticadorJWKS struct {
	url     string
	cliente *http.Client
	parser  *jwt.Parser

	// El canal permite esperar una recarga concurrente respetando el plazo de la petición.
	acceso     chan struct{}
	llaves     keyfunc.Keyfunc
	vencen     time.Time
	reintentar time.Time
	falloCarga bool
}

// NuevoAutenticadorJWKS valida credenciales de PT6 con el JWKS de la URL configurada.
// La primera descarga ocurre al validar un token y deja operativos los endpoints públicos.
func NuevoAutenticadorJWKS(url string) Autenticador {
	return &autenticadorJWKS{
		url:     url,
		cliente: &http.Client{Timeout: tiempoLimiteJWKS},
		parser: jwt.NewParser(
			jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
			jwt.WithIssuer(emisorPT6),
			jwt.WithAudience(audienciaPT6),
			jwt.WithExpirationRequired(),
		),
		acceso: make(chan struct{}, 1),
	}
}

func (a *autenticadorJWKS) Autenticar(ctx context.Context, r *http.Request) (Identidad, error) {
	credencial := ExtraerTokenPeticion(r)
	if credencial == "" {
		return Identidad{}, errCredencialInvalida
	}

	var c claimsPT6
	_, err := a.parser.ParseWithClaims(credencial, &c, func(token *jwt.Token) (any, error) {
		kid, _ := token.Header["kid"].(string)
		if kid == "" {
			return nil, errCredencialInvalida
		}
		return a.buscarLlave(ctx, token)
	})
	if errors.Is(err, ErrServicioIdentidadNoDisponible) {
		return Identidad{}, ErrServicioIdentidadNoDisponible
	}
	if err != nil {
		return Identidad{}, errCredencialInvalida
	}
	id, err := uuid.Parse(c.Subject)
	if err != nil || id == uuid.Nil {
		return Identidad{}, errCredencialInvalida
	}
	return Identidad{UsuarioID: id.String(), Permisos: c.Permisos}, nil
}

func (a *autenticadorJWKS) buscarLlave(ctx context.Context, token *jwt.Token) (any, error) {
	ctx, cancelar := context.WithTimeout(ctx, tiempoLimiteJWKS)
	defer cancelar()
	select {
	case a.acceso <- struct{}{}:
		defer func() { <-a.acceso }()
	case <-ctx.Done():
		return nil, ErrServicioIdentidadNoDisponible
	}

	ahora := time.Now()
	vigentes := a.llaves != nil && ahora.Before(a.vencen)
	if vigentes {
		llave, err := a.llaves.KeyfuncCtx(ctx)(token)
		if !errors.Is(err, jwkset.ErrKeyNotFound) {
			return llave, err
		}
	}
	if ahora.Before(a.reintentar) {
		if !vigentes || a.falloCarga {
			return nil, ErrServicioIdentidadNoDisponible
		}
		return nil, jwkset.ErrKeyNotFound
	}

	// Un kid nuevo puede indicar rotación. Se limita la frecuencia de recarga y
	// se reemplaza el conjunto completo para que las llaves retiradas dejen de valer.
	storage, err := jwkset.NewStorageFromHTTP(a.url, jwkset.HTTPClientStorageOptions{
		Client:      a.cliente,
		Ctx:         ctx,
		HTTPTimeout: tiempoLimiteJWKS,
	})
	a.reintentar = time.Now().Add(pausaRecargaJWKS)
	a.falloCarga = err != nil
	if err != nil {
		return nil, ErrServicioIdentidadNoDisponible
	}

	llaves, err := keyfunc.New(keyfunc.Options{Storage: storage})
	if err != nil {
		a.falloCarga = true
		return nil, ErrServicioIdentidadNoDisponible
	}
	a.llaves = llaves
	a.vencen = time.Now().Add(vigenciaLlavesJWKS)
	return a.llaves.KeyfuncCtx(ctx)(token)
}
