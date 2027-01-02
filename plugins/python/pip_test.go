package python

import (
	"github.com/prunesh/prunesh/internal/testcontract"
	"slices"
	"testing"
)

func TestPythonPipDispatch(t *testing.T) {
	m := &Module{name: "python"}
	args := []string{"-u", "-m", "pip", "install", "requests"}
	got, changed := testcontract.ChangedArgs(t, m, args)
	if !changed || !slices.Equal(got, []string{"-u", "-m", "pip", "install", "--progress-bar=off", "requests"}) {
		t.Fatalf("rewrite = %v, %v", got, changed)
	}
	for _, args := range [][]string{{"script.py", "-m", "pip"}, {"-c", "print(1)", "-m", "pip"}, {"-m", "pip", "list", "--format=json"}, {"-m", "pip", "install", "--progress-bar=on", "requests"}} {
		if testcontract.Captures(t, m, args) {
			t.Fatalf("unexpected capture %v", args)
		}
	}
}
