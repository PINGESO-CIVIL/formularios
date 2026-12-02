// Package pruebapg prepara una base PostgreSQL real y aislada para las pruebas (DAS §9).
//
// Lee TEST_DATABASE_URL (una base a la que el usuario pueda crear bases nuevas), crea una
// base con nombre aleatorio por prueba, le aplica las migraciones goose de db/migrations y
// la elimina al terminar. Sin TEST_DATABASE_URL la prueba se omite.
//
// Ejemplo local: levante un postgres:17.11 desechable con usuario y clave de su elección y
// exporte TEST_DATABASE_URL con la forma postgres://<usuario>:<clave>@127.0.0.1:<puerto>/<base>
// antes de correr go test ./... (las credenciales nunca se escriben en el código).
//
// Solo lo importan pruebas: la API nunca migra al arrancar (MF-03).
package pruebapg

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // driver database/sql "pgx" para goose
	"github.com/pressly/goose/v3"
)

// VariableEntorno es la variable con la conexión de administración para las pruebas.
const VariableEntorno = "TEST_DATABASE_URL"

// NuevaBase crea una base migrada para la prueba y devuelve un pool conectado a ella.
func NuevaBase(t testing.TB) *pgxpool.Pool {
	t.Helper()
	admin := os.Getenv(VariableEntorno)
	if admin == "" {
		t.Skipf("se omite: defina %s para probar contra PostgreSQL real", VariableEntorno)
	}

	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()

	nombre := "prueba_" + sufijoAleatorio(t)
	conexionAdmin, err := pgx.Connect(ctx, admin)
	if err != nil {
		t.Fatalf("conectar a %s: %v", VariableEntorno, err)
	}
	defer conexionAdmin.Close(ctx)
	if _, err := conexionAdmin.Exec(ctx, "CREATE DATABASE "+nombre); err != nil {
		t.Fatalf("crear base de prueba: %v", err)
	}
	t.Cleanup(func() {
		ctxLimpieza, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancelar()
		conexion, err := pgx.Connect(ctxLimpieza, admin)
		if err != nil {
			t.Logf("no se pudo eliminar la base %s: %v", nombre, err)
			return
		}
		defer conexion.Close(ctxLimpieza)
		if _, err := conexion.Exec(ctxLimpieza, "DROP DATABASE IF EXISTS "+nombre+" WITH (FORCE)"); err != nil {
			t.Logf("no se pudo eliminar la base %s: %v", nombre, err)
		}
	})

	urlPrueba := conBase(t, admin, nombre)
	migrar(ctx, t, urlPrueba)

	pool, err := pgxpool.New(ctx, urlPrueba)
	if err != nil {
		t.Fatalf("crear pool de prueba: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// migrar aplica todas las migraciones goose del servicio, igual que el contenedor migrate.
func migrar(ctx context.Context, t testing.TB, urlBase string) {
	t.Helper()
	db, err := sql.Open("pgx", urlBase)
	if err != nil {
		t.Fatalf("abrir base para migrar: %v", err)
	}
	defer db.Close()
	proveedor, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS(directorioMigraciones(t)))
	if err != nil {
		t.Fatalf("preparar migraciones goose: %v", err)
	}
	if _, err := proveedor.Up(ctx); err != nil {
		t.Fatalf("aplicar migraciones goose: %v", err)
	}
}

// directorioMigraciones ubica apps/api/db/migrations desde este archivo, para que funcione
// desde cualquier paquete de prueba.
func directorioMigraciones(t testing.TB) string {
	t.Helper()
	_, archivo, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("no se pudo ubicar el directorio de migraciones")
	}
	return filepath.Join(filepath.Dir(archivo), "..", "..", "..", "db", "migrations")
}

func conBase(t testing.TB, admin, nombre string) string {
	t.Helper()
	u, err := url.Parse(admin)
	if err != nil {
		t.Fatalf("%s no es una URL válida", VariableEntorno)
	}
	u.Path = "/" + nombre
	return u.String()
}

func sufijoAleatorio(t testing.TB) string {
	t.Helper()
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		t.Fatalf("generar nombre de base: %v", err)
	}
	return hex.EncodeToString(b)
}
