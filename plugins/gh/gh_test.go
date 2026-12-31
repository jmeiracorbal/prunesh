package gh

import (
	"strings"
	"testing"
)

func TestChecksPreserveFailures(t *testing.T) {
	m := &Module{}
	args := []string{"-R", "owner/repo", "pr", "checks"}
	raw := "pass-name\tfail\t2s\thttps://example.com/fail\nci\tpass\t1s\thttps://example.com/pass\n"
	if got := m.FilterOutput(args, raw, 1); got != raw {
		t.Fatalf("nonzero checks changed: %q", got)
	}
	got := m.FilterOutput(args, raw, 0)
	if !strings.Contains(got, "https://example.com/fail") || strings.Contains(got, "https://example.com/pass") {
		t.Fatalf("check status incorrectly interpreted: %q", got)
	}
	if m.Captures([]string{"run", "view", "--log-failed"}) {
		t.Fatal("explicit diagnostic logs must not be captured")
	}
}
