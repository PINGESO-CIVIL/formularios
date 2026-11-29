package api

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const moduloAPI = "github.com/PINGESO-CIVIL/ms-formularios-pingeso/apps/api"

// MF-30 y MF-03: verificación estática de los límites de capas Clean Architecture
// (Handler -> Service -> Store, DAS §2 y §3) y de que la API nunca importa goose.
func TestLimitesDeCapas(t *testing.T) {
	raizAPI := filepath.Join("..", "..")

	reglas := []struct {
		nombre          string
		directorio      string
		incluirPruebas  bool
		prefijosProhibs []string
	}{
		{
			nombre:         "handler no importa store, repository ni pgx",
			directorio:     filepath.Join(raizAPI, "internal", "api"),
			incluirPruebas: true,
			prefijosProhibs: []string{
				moduloAPI + "/internal/store",
				moduloAPI + "/internal/repository",
				"github.com/jackc/pgx",
			},
		},
		{
			nombre:         "service no conoce HTTP, handlers, store ni SQL",
			directorio:     filepath.Join(raizAPI, "internal", "service"),
			incluirPruebas: false,
			prefijosProhibs: []string{
				"net/http",
				"github.com/danielgtaylor/huma",
				"github.com/go-chi/chi",
				moduloAPI + "/internal/api",
				moduloAPI + "/internal/store",
				moduloAPI + "/internal/repository",
				"github.com/jackc/pgx",
			},
		},
		{
			nombre:         "store no importa handlers ni HTTP",
			directorio:     filepath.Join(raizAPI, "internal", "store"),
			incluirPruebas: false,
			prefijosProhibs: []string{
				"net/http",
				"github.com/danielgtaylor/huma",
				"github.com/go-chi/chi",
				moduloAPI + "/internal/api",
			},
		},
		{
			nombre:         "cmd/api nunca ejecuta migraciones goose al arrancar (MF-03)",
			directorio:     filepath.Join(raizAPI, "cmd", "api"),
			incluirPruebas: false,
			prefijosProhibs: []string{
				"github.com/pressly/goose",
			},
		},
	}

	fset := token.NewFileSet()
	for _, regla := range reglas {
		t.Run(regla.nombre, func(t *testing.T) {
			revisados := 0
			err := filepath.WalkDir(regla.directorio, func(ruta string, entrada fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if entrada.IsDir() || !strings.HasSuffix(ruta, ".go") {
					return nil
				}
				if !regla.incluirPruebas && strings.HasSuffix(ruta, "_test.go") {
					return nil
				}

				archivo, err := parser.ParseFile(fset, ruta, nil, parser.ImportsOnly)
				if err != nil {
					return err
				}
				revisados++

				for _, imp := range archivo.Imports {
					paquete := strings.Trim(imp.Path.Value, `"`)
					for _, prohibido := range regla.prefijosProhibs {
						assert.False(t,
							paquete == prohibido || strings.HasPrefix(paquete, prohibido+"/"),
							"archivo %s no debe importar %s", ruta, paquete,
						)
					}
				}
				return nil
			})
			require.NoError(t, err)
			require.Positive(t, revisados, "debe analizar al menos un archivo Go en %s", regla.directorio)
		})
	}
}
