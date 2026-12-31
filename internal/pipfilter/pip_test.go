package pipfilter

import (
	"slices"
	"strings"
	"testing"
)

func TestRewriteAndFilter(t *testing.T) {
	args := []string{"install", "requests"}
	got, changed := Rewrite(args)
	if !changed || !slices.Equal(got, []string{"install", "--progress-bar=off", "requests"}) || len(args) != 2 {
		t.Fatalf("rewrite = %v, %v; original %v", got, changed, args)
	}
	raw := "Collecting requests\nDownloading requests.whl\nSuccessfully installed requests\nWARNING: diagnostic\n"
	out := FilterOutput(got, raw, 0)
	if strings.Contains(out, "Downloading") || !strings.Contains(out, "Successfully installed") || !strings.Contains(out, "WARNING:") {
		t.Fatalf("unexpected output %q", out)
	}
	if FilterOutput(got, raw, 1) != raw {
		t.Fatal("error output changed")
	}
	for _, args := range [][]string{{"list", "--format=json"}, {"uninstall", "requests"}, {"freeze"}} {
		if Captures(args) {
			t.Fatalf("unsafe capture %v", args)
		}
	}
}
