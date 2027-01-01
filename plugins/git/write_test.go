package git

import (
	"github.com/prunesh/prunesh/internal/testcontract"
	"strings"
	"testing"
)

func TestFilterStashListCap(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 30; i++ {
		sb.WriteString("stash@{0}: WIP on main\n")
	}
	out := filterStashList(sb.String())
	if !strings.Contains(out, "+10 more") {
		t.Fatalf("got %q", out)
	}
}

func TestFilterBranchCap(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("* main\n")
	for i := 0; i < 25; i++ {
		sb.WriteString("  branch\n")
	}
	out := filterBranch(sb.String())
	if !strings.Contains(out, "+10 more") {
		t.Fatalf("got %q", out)
	}
}

func TestPotentiallyInteractiveGitOperationsInherit(t *testing.T) {
	m:=&Module{}
	for _,args:=range [][]string{{"push"},{"push","-v"},{"pull"},{"fetch"},{"commit"},{"add","-p"},{"rebase","-i","HEAD~2"},{"stash","pop"}} {
		if testcontract.Captures(t,m,args) { t.Fatalf("write/interactive operation captured: %v",args) }
	}
}

