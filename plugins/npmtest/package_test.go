package npmtest

import (
	"github.com/prunesh/prunesh/internal/testcontract"
	"strings"
	"testing"
)

func TestNpmPackageOperations(t *testing.T) {
	m := &npmModule{}
	raw := "added 2 packages\n2 packages are looking for funding\n  run `npm fund` for details\n3 vulnerabilities (1 high)\n"
	got := testcontract.Output(t, m, []string{"ci"}, raw, 0)
	if strings.Contains(got, "funding") || !strings.Contains(got, "1 high") {
		t.Fatalf("unexpected package output: %q", got)
	}
	if testcontract.Output(t, m, []string{"audit"}, raw, 1) != raw ||
		testcontract.Output(t, m, []string{"audit", "--json"}, raw, 0) != raw {
		t.Fatal("audit findings or machine output changed")
	}
}
