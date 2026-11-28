// Package archrules_test comprueba las reglas de arquitectura del ERP: las que miran contexts/,
// host/ y cmd/. Las del framework están en pkg/testing/archtest, que no lee rutas del ERP para que
// el framework pase sus pruebas solo, sin el ERP al lado.
package archrules_test

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jhermoso/karpo-fw-go/pkg/testing/archtest"
)

// module es la ruta del módulo del ERP, leída de su go.mod: así las reglas siguen valiendo cuando
// el ERP pase a su propio módulo.
var module = modulePath()

func modulePath() string {
	r, err := archtest.FindProjectRoot(".")
	if err != nil {
		panic(err)
	}
	f, err := os.Open(filepath.Join(r, "go.mod"))
	if err != nil {
		panic(err)
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(s.Text()), "module "); ok {
			return strings.Trim(strings.TrimSpace(rest), `"`)
		}
	}
	panic("go.mod has no module line")
}

func root(t *testing.T, parts ...string) string {
	t.Helper()
	r, err := archtest.FindProjectRoot(".")
	if err != nil {
		t.Fatalf("could not locate project root: %v", err)
	}
	return filepath.Join(append([]string{r}, parts...)...)
}

// El módulo leído es el del repositorio, no uno vacío ni otro.
func TestModule_IsReadFromGoMod(t *testing.T) {
	if !strings.HasPrefix(module, "github.com/jhermoso/karpo-") {
		t.Fatalf("module = %q", module)
	}
}

// Regla 7: los contextos delimitados hablan a través de contratos. Un contexto sólo puede
// importar otro a través de su paquete de contratos (Published Language y Open Host Service), y
// nunca en su dominio.
func TestContexts_DependOnEachOtherThroughContracts(t *testing.T) {
	dirs, err := os.ReadDir(root(t, "contexts"))
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		name := d.Name()
		imps, err := archtest.Imports(root(t, "contexts", name), true)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range imps {
			rest, ok := strings.CutPrefix(imp.Path, module+"/contexts/")
			if !ok {
				continue
			}
			checked++
			other, sub, _ := strings.Cut(rest, "/")
			if other == name {
				continue
			}
			if sub != "contracts" || strings.Contains(filepath.ToSlash(imp.File), "/domain/") {
				t.Errorf("%s imports %s: contexts may only use other contexts' contracts, outside their domain", imp.File, imp.Path)
			}
		}
	}
	// Si el módulo no fuera el de las importaciones, la regla no vería nada y pasaría en falso.
	if checked == 0 {
		t.Fatalf("no import of %s/contexts/ seen: the rule is looking with the wrong module", module)
	}
}

// Regla 9: OpenTelemetry nunca entra en los contextos delimitados (la parte del framework la
// comprueba pkg/testing/archtest).
func TestOpenTelemetry_StaysOutOfTheContexts(t *testing.T) {
	archtest.AssertTreeDoesNotImport(t, root(t, "contexts"), []string{"go.opentelemetry.io"})
}
