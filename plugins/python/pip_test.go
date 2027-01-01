package python

import (
	"slices"
	"testing"
)

func TestPythonPipDispatch(t *testing.T) {
	m := &Module{name: "python"}
	args := []string{"-u", "-m", "pip", "install", "requests"}
	got, changed := m.rewrite(args)
	if !changed || !slices.Equal(got, []string{"-u", "-m", "pip", "install", "--progress-bar=off", "requests"}) {
		t.Fatalf("rewrite = %v, %v", got, changed)
	}
	for _, args := range [][]string{{"script.py", "-m", "pip"}, {"-c", "print(1)", "-m", "pip"}, {"-m", "pip", "list", "--format=json"}} {
		if m.captures(args) {
			t.Fatalf("unexpected capture %v", args)
		}
	}
}
