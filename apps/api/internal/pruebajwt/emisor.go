// Package pruebajwt proporciona un emisor RS256 efímero para pruebas de la API.
package pruebajwt

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
)

type Emisor struct {
	llave *rsa.PrivateKey
	kid   string
}

func Nuevo(t testing.TB, kid string) *Emisor {
	t.Helper()
	llave, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	return &Emisor{llave: llave, kid: kid}
}

func Claims(sujeto string, permisos ...string) jwt.MapClaims {
	return jwt.MapClaims{
		"iss":      "pingeso-identidad",
		"aud":      []string{"pingeso"},
		"exp":      time.Now().Add(15 * time.Minute).Unix(),
		"sub":      sujeto,
		"permisos": permisos,
	}
}

func (e *Emisor) Firmar(t testing.TB, claims jwt.MapClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = e.kid
	firmado, err := token.SignedString(e.llave)
	require.NoError(t, err)
	return firmado
}

func (e *Emisor) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	llave := e.llave.PublicKey
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
		"kty": "RSA", "alg": "RS256", "use": "sig", "kid": e.kid,
		"n": base64.RawURLEncoding.EncodeToString(llave.N.Bytes()),
		"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(llave.E)).Bytes()),
	}}})
}
