package readcmd

import (
	"github.com/prunesh/prunesh/internal/testcontract"
	"strings"
	"testing"
)

func TestFilterSingleFile(t *testing.T) {
	m := &Module{name: "cat"}
	raw := strings.Repeat("// comment\nvar x = 1\n", 50)
	out := testcontract.Output(t, m, []string{"main.go"}, raw, 0)
	if out == raw {
		t.Fatal("expected comment strip")
	}
	if strings.Contains(out, "// comment") {
		t.Fatalf("comments remain: %s", out)
	}
}

func TestFilterMultipleFilesPassthrough(t *testing.T) {
	m := &Module{name: "cat"}
	raw := "a\nb\n"
	if got := testcontract.Output(t, m, []string{"a.go", "b.go"}, raw, 0); got != raw {
		t.Fatalf("multi-file must pass through, got %q", got)
	}
}

func TestExplicitReadRangesInherit(t *testing.T) {
	m:=&Module{name:"head"}
	for _,args:=range [][]string{{"-n","10","src/main.go"},{"-c","5","src/main.go"},{"-"},{"a","b"}} {
		if filePath(args)!="" || testcontract.Captures(t,m,args) { t.Fatalf("explicit read captured: %v",args) }
	}
}
