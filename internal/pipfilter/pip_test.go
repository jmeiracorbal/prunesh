package pipfilter

import (
	"slices"
	"strings"
	"testing"

	"github.com/prunesh/prunesh/contract"
)

func TestPrepareAndFilter(t *testing.T) {
	args := []string{"install", "requests"}
	plan := Prepare(args)
	got := plan.Args
	if plan.Mode != contract.Capture || !slices.Equal(got, []string{"install", "--progress-bar=off", "requests"}) || len(args) != 2 {
		t.Fatalf("plan = %+v; original %v", plan, args)
	}
	raw := "Collecting requests\nDownloading requests.whl\nSuccessfully installed requests\nWARNING: diagnostic\n"
	out := FilterOutput(got, raw, 0)
	if strings.Contains(out, "Downloading") || !strings.Contains(out, "Successfully installed") || !strings.Contains(out, "WARNING:") {
		t.Fatalf("unexpected output %q", out)
	}
	if FilterOutput(got, raw, 1) != raw {
		t.Fatal("error output changed")
	}
	for _, args := range [][]string{{"list", "--format=json"}, {"uninstall", "requests"}, {"freeze"}, {"install", "--progress-bar=on", "requests"}, {"install", "--progress-bar=off", "requests"}} {
		if plan := Prepare(args); plan.Mode != contract.Inherit || !slices.Equal(plan.Args, args) || len(plan.Env) != 0 {
			t.Fatalf("unsafe capture %v", args)
		}
	}
}
