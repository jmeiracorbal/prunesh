package git

import (
	"github.com/prunesh/prunesh/internal/testcontract"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestRewriteStatusInjectsPorcelain(t *testing.T) {
	m := &Module{}
	got, ok := testcontract.ChangedArgs(t, m, []string{"status"})
	if !ok {
		t.Fatal("expected rewrite")
	}
	want := []string{"status", "--porcelain", "-b"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestRewriteStatusKeepsGlobals(t *testing.T) {
	m := &Module{}
	got, ok := testcontract.ChangedArgs(t, m, []string{"-C", "/tmp", "status"})
	if !ok {
		t.Fatal("expected rewrite")
	}
	want := []string{"-C", "/tmp", "status", "--porcelain", "-b"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestRewriteStatusSkipsExplicitFormat(t *testing.T) {
	m := &Module{}
	_, ok := testcontract.ChangedArgs(t, m, []string{"status", "--porcelain"})
	if ok {
		t.Fatal("user --porcelain must not be replaced")
	}
	_, ok = testcontract.ChangedArgs(t, m, []string{"status", "--long"})
	if ok {
		t.Fatal("user --long must not be replaced")
	}
}

func TestRewriteNonStatus(t *testing.T) {
	m := &Module{}
	_, ok := testcontract.ChangedArgs(t, m, []string{"diff"})
	if ok {
		t.Fatal("diff must not inject status flags")
	}
}

func TestRewriteLogInjectsPretty(t *testing.T) {
	m := &Module{}
	got, ok := testcontract.ChangedArgs(t, m, []string{"log"})
	if !ok {
		t.Fatal("expected rewrite")
	}
	want := []string{"log", "--pretty=format:%h %s (%ar) <%an>", "-10"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestRewriteLogHonorsUserFormatAndLimit(t *testing.T) {
	m := &Module{}
	_, ok := testcontract.ChangedArgs(t, m, []string{"log", "--oneline", "-n", "20"})
	if ok {
		t.Fatal("user format and limit must not be rewritten")
	}
}

func TestRewriteLogInjectsLimitForOneline(t *testing.T) {
	m := &Module{}
	got, ok := testcontract.ChangedArgs(t, m, []string{"log", "--oneline"})
	if !ok {
		t.Fatal("expected -50 when user passed format without limit")
	}
	if !reflect.DeepEqual(got, []string{"log", "-50", "--oneline"}) {
		t.Fatalf("got %v", got)
	}
}

func TestFilterLogDefaultCap(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&sb, "commit abc%04d\nAuthor: Dev <dev@example.com>\n\n    fix %d\n\n", i, i)
	}
	out := filterLog(nil, sb.String())
	if strings.Count(out, "commit ") != 10 {
		t.Fatalf("expected 10 commits, got %d\n%s", strings.Count(out, "commit "), out)
	}
}

func TestRewriteIncompleteGlobal(t *testing.T) {
	m := &Module{}
	_, ok := testcontract.ChangedArgs(t, m, []string{"-C"})
	if ok {
		t.Fatal("incomplete -C must not rewrite")
	}
}

func TestFilterStatusPorcelainBranch(t *testing.T) {
	raw := "## main...origin/main\n M a.go\nA  b.go\n?? c.go\n"
	out := filterStatus(raw)
	if !strings.Contains(out, "* main...origin/main") {
		t.Fatalf("expected branch, got %q", out)
	}
	if !strings.Contains(out, "Staged") || !strings.Contains(out, "Modified") || !strings.Contains(out, "Untracked") {
		t.Fatalf("expected groups, got %q", out)
	}
}

func TestFilterStatusPorcelainClean(t *testing.T) {
	raw := "## main\n"
	out := filterStatus(raw)
	if !strings.Contains(out, "* main") || !strings.Contains(out, "clean") {
		t.Fatalf("got %q", out)
	}
}
