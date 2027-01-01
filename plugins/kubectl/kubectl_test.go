package kubectl

import (
	"github.com/prunesh/prunesh/internal/testcontract"
	"strings"
	"testing"
)

func TestFormatsAndDiagnostics(t *testing.T) {
	m := &Module{}
	for _, tc := range []struct{ args []string; raw string; code int }{
		{[]string{"get", "pods", "-ojson"}, "{\n  \"metadata\": {\"uid\": \"abc\"}\n}\n", 0},
		{[]string{"get", "pods", "-o", "yaml"}, "metadata:\n  uid: abc\n", 0},
		{[]string{"describe", "pod", "web"}, "Error:  access denied\n", 1},
		{[]string{"logs", "--follow", "web"}, "line\n", 0},
	} {
		if got := testcontract.Output(t, m, tc.args, tc.raw, tc.code); got != tc.raw {
			t.Fatalf("changed protected output: %q", got)
		}
	}
	raw := "Name:          web\nConditions:\n  Ready:       False\nEvents:\n  Warning      FailedScheduling\n"
	got := testcontract.Output(t, m, []string{"describe", "pod", "web"}, raw, 0)
	if len(got) >= len(raw) || !strings.Contains(got, "Ready: False") || !strings.Contains(got, "FailedScheduling") {
		t.Fatalf("describe lost diagnostics or failed to compact: %q", got)
	}
}
