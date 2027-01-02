package ls

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/testcontract"
)

func TestPlainListingPreservesArgsAndLocale(t *testing.T) {
	m:=&Module{}
	for _,args:=range [][]string{nil,{"src"}} {
		plan:=testcontract.Plan(t,m,args)
		if plan.Mode!=contract.Capture || !slices.Equal(plan.Args,args) || len(plan.Env)!=0 {
			t.Fatalf("plain listing modified: %+v",plan)
		}
	}
}

func TestExplicitListingFormatsInherit(t *testing.T) {
	m:=&Module{}
	for _,args:=range [][]string{{"-la"},{"-lh"},{"-1"},{"--color=always"},{"--","-name"},{"a","b"}} {
		if testcontract.Captures(t,m,args) { t.Fatalf("explicit listing captured: %v",args) }
	}
}

func TestFilterNamesCompact(t *testing.T) {
	m:=&Module{}
	var raw strings.Builder
	for i:=0;i<40;i++ { fmt.Fprintf(&raw,"handler_%02d.go\n",i) }
	out:=testcontract.Output(t,m,nil,raw.String(),0)
	if !strings.Contains(out,"40 entries") || strings.Contains(out,"40 files") || strings.Count(out,"handler_")>10 || !strings.Contains(out,"more") {
		t.Fatalf("incorrect native listing summary: %s",out)
	}
}

func TestFilterSmallUnchanged(t *testing.T) {
	raw:="main.go\ngo.mod\n"
	if got:=testcontract.Output(t,&Module{},nil,raw,0);got!=raw { t.Fatalf("small listing changed: %q",got) }
}

func TestListingFailureUnchanged(t *testing.T) {
	raw:=strings.Repeat("diagnostic\n",20)
	if got:=testcontract.Output(t,&Module{},nil,raw,2);got!=raw { t.Fatalf("diagnostic changed: %q",got) }
}
