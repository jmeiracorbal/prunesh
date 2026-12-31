package proxy_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/prunesh/prunesh/internal/proxy"
	"github.com/prunesh/prunesh/plugins/gain"

	_ "github.com/prunesh/prunesh/plugins/pip"
)

func TestBuiltinSingleExecutionAndPassthrough(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		wantArgs string
		wantOutput string
		wantRecords int
	}{
		{"filtered", []string{"install", "requests"}, "install --progress-bar=off requests\n", "Successfully installed requests\n", 1},
		{"structured", []string{"list", "--format=json"}, "list --format=json\n", "[{\"name\": \"requests\"}]\n", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			dir := t.TempDir()
			invocations := filepath.Join(dir, "invocations")
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("PRUNESH_TEST_INVOCATIONS", invocations)
			fixture, err := os.ReadFile("testdata/pip")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "pip"), fixture, 0o755); err != nil {
				t.Fatal(err)
			}
			out := captureStdout(t, func() int { return proxy.Run("pip", tc.args) })
			if out != tc.wantOutput {
				t.Fatalf("stdout = %q, want %q", out, tc.wantOutput)
			}
			got, err := os.ReadFile(invocations)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.wantArgs || strings.Count(string(got), "\n") != 1 {
				t.Fatalf("unexpected execution sequence %q", got)
			}
			tr, err := gain.Open()
			if err != nil {
				t.Fatal(err)
			}
			defer tr.Close()
			s, err := tr.GetSummary()
			if err != nil || s.TotalCommands != tc.wantRecords {
				t.Fatalf("gain summary %+v, error %v", s, err)
			}
		})
	}
}
