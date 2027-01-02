package python

import (
	"github.com/prunesh/prunesh/internal/testcontract"
	"strings"
	"testing"
)

func TestPytestAndPipPlan(t *testing.T) {
	m := &Module{name: "python"}
	if testcontract.Captures(t, m, []string{"-m", "pytest", "-v"}) {
		t.Fatal("verbose pytest must inherit")
	}
	plan := testcontract.Plan(t, m, []string{"-m", "pip", "install", "pytest"})
	if !strings.Contains(strings.Join(plan.Args, " "), "--progress-bar=off") {
		t.Fatalf("expected pip install plan, got %+v", plan)
	}
}

func TestFilterOutputNonPytestPassthrough(t *testing.T) {
	m := &Module{name: "python3"}
	raw := "Hello from python\n"
	out := testcontract.Output(t, m, []string{"-c", "print('Hello from python')"}, raw, 0)
	if out != raw {
		t.Fatalf("got %q", out)
	}
}

func TestFilterOutputPytestUsesFilter(t *testing.T) {
	m := &Module{name: "python3"}
	raw := "collected 1 items\n============================== 1 passed in 0.01s ==============================\n"
	out := testcontract.Output(t, m, []string{"-m", "pytest"}, raw, 0)
	if !strings.Contains(out, "1 passed in 0.01s") {
		t.Fatalf("got %q", out)
	}
}
