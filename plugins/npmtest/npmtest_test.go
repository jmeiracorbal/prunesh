package npmtest

import (
	"github.com/prunesh/prunesh/internal/testcontract"
	"strings"
	"testing"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/registry"
)

func TestFilterJestSuccess(t *testing.T) {
	raw := `> project@1.0.0 test
> jest

PASS src/a.test.ts
PASS src/b.test.ts
PASS src/c.test.ts

Test Suites: 3 passed, 3 total
Tests:       15 passed, 15 total
Snapshots:   0 total
Time:        2.345 s
`
	out := testcontract.Output(t, &npmModule{}, []string{"test"}, raw, 0)
	if !strings.Contains(out, "Test Suites: 3 passed") || !strings.Contains(out, "Tests:       15 passed") {
		t.Fatalf("got %q", out)
	}
	if strings.Contains(out, "PASS src/a") {
		t.Fatalf("pass lines should be removed, got %q", out)
	}
	if registry.EstimateTokens(out) >= registry.EstimateTokens(raw) {
		t.Fatal("filtered output should use fewer tokens")
	}
}

func TestFailedTestDiagnosticsRemainNative(t *testing.T) {
	raw := "FAIL src/broken.test.ts\n  diagnostic with custom formatting\nTests: 1 failed, 14 passed, 15 total\n"
	for _, tc := range []struct {
		module contract.Module
		args []string
	}{
		{&npmModule{}, []string{"test"}},
		{&pnpmModule{}, []string{"test"}},
		{&npxModule{}, []string{"jest"}},
	} {
		if got:=testcontract.Output(t,tc.module,tc.args,raw,1);got!=raw {
			t.Errorf("%s changed failure output: %q",tc.module.Name(),got)
		}
	}
}

func TestIsPackageTest(t *testing.T) {
	if !IsPackageTest([]string{"test"}) {
		t.Fatal("npm test")
	}
	if !IsPackageTest([]string{"run", "test"}) {
		t.Fatal("npm run test")
	}
	if IsPackageTest([]string{"install"}) {
		t.Fatal("npm install must not match")
	}
}

func TestIsNpxTest(t *testing.T) {
	if !IsNpxTest([]string{"vitest", "run"}) {
		t.Fatal("npx vitest")
	}
	if !IsNpxTest([]string{"jest"}) {
		t.Fatal("npx jest")
	}
	if IsNpxTest([]string{"create-react-app"}) {
		t.Fatal("npx create-react-app must not match")
	}
}

func TestNpmPassthroughNonTest(t *testing.T) {
	m := &npmModule{}
	raw := "added 1 package\n"
	out := testcontract.Output(t, m, []string{"install", "lodash"}, raw, 0)
	if out != raw {
		t.Fatalf("got %q", out)
	}
}
