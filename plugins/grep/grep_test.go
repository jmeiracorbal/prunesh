package grep

import (
	"github.com/prunesh/prunesh/internal/testcontract"
	"fmt"
	"strings"
	"testing"
)

func TestPlainSearchPreservesArguments(t *testing.T) {
	m:=&Module{}
	args:=[]string{"foo","."}
	_,changed:=testcontract.ChangedArgs(t,m,args)
	if changed || !testcontract.Captures(t,m,args) { t.Fatal("plain grep must capture without injecting output flags") }
}

func TestRewriteSkipsWhenPresent(t *testing.T) {
	m := &Module{}
	_, ok := testcontract.ChangedArgs(t, m, []string{"-nH", "foo", "."})
	if ok {
		t.Fatal("already has -nH")
	}
}

func TestExplicitGrepOutputInherits(t *testing.T) {
	m:=&Module{}
	for _,args:=range [][]string{{"-c","foo"},{"-z","foo"},{"-o","foo"},{"--line-buffered","foo"},{"-A","4","foo"}} {
		if testcontract.Captures(t,m,args) { t.Fatalf("explicit format captured: %v",args) }
	}
}

func TestFilterGroupsLikeRg(t *testing.T) {
	m := &Module{}
	var sb strings.Builder
	for i := 0; i < 15; i++ {
		for j := 0; j < 12; j++ {
			fmt.Fprintf(&sb, "src/file_%02d.go:%d:    return fmt.Errorf(\"error %d\")\n", i, j+1, j)
		}
	}
	raw := sb.String()
	out := testcontract.Output(t, m, nil, raw, 0)
	if out == raw {
		t.Fatal("expected grouped output")
	}
	if !strings.Contains(out, "180 matches") {
		t.Fatalf("got %s", out)
	}
	if !strings.Contains(out, "15 files") {
		t.Fatalf("got %s", out)
	}
}
