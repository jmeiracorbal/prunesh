package proxy_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/proxy"
	"github.com/prunesh/prunesh/internal/registry"
	"github.com/prunesh/prunesh/internal/testcontract"
	"github.com/prunesh/prunesh/plugins/gain"

	_ "github.com/prunesh/prunesh/plugins/cargo"
	_ "github.com/prunesh/prunesh/plugins/docker"
	_ "github.com/prunesh/prunesh/plugins/find"
	_ "github.com/prunesh/prunesh/plugins/gh"
	_ "github.com/prunesh/prunesh/plugins/go"
	_ "github.com/prunesh/prunesh/plugins/kubectl"
	_ "github.com/prunesh/prunesh/plugins/npmtest"
	_ "github.com/prunesh/prunesh/plugins/pytest"
	_ "github.com/prunesh/prunesh/plugins/python"
	_ "github.com/prunesh/prunesh/plugins/readcmd"
	_ "github.com/prunesh/prunesh/plugins/tree"
)

// The same public execution plan is used by every builtin.
func TestExplicitFormatsAndInteractiveOperationsInherit(t *testing.T) {
	cases:=[][]string{
		{"go","test","-json","./..."},
		{"go","test","-v","./..."},
		{"go","test","-bench=."},
		{"go","build","-json","./..."},
		{"go","run","."},
		{"git","status","--porcelain=v2","-z"},
		{"git","log","--oneline"},
		{"git","diff","--name-only"},
		{"git","commit"},
		{"git","add","-p"},
		{"git","rebase","-i","HEAD~2"},
		{"git","push","origin"},
		{"ls","-lh"},
		{"ls","-1"},
		{"ls","--color=always"},
		{"grep","-c","needle"},
		{"grep","-z","needle"},
		{"grep","--line-buffered","needle"},
		{"rg","--json","needle"},
		{"rg","--files"},
		{"rg","--replace","value","needle"},
		{"find",".","-print0"},
		{"find",".","-exec","echo","{}",";"},
		{"find",".","-printf","%p"},
		{"tree","-J"},
		{"tree","-X"},
		{"cargo","build","--message-format=json"},
		{"cargo","test","--","--nocapture"},
		{"cargo","run"},
		{"pytest","--pdb"},
		{"pytest","--collect-only"},
		{"pytest","-s"},
		{"python","-m","pytest","--trace"},
		{"python","-m","pytest","-v"},
		{"python","-m","pip","list","--format=json"},
		{"python","script.py"},
		{"cat","-n","file"},
		{"head","-c","12","file"},
		{"tail","-f","file"},
		{"docker","inspect","container"},
		{"docker","ps","--no-trunc"},
		{"docker","logs","--follow","container"},
		{"docker","exec","-it","container","sh"},
		{"kubectl","get","pods","-ojson"},
		{"kubectl","logs","--timestamps","pod"},
		{"gh","pr","list","--json","number"},
		{"gh","pr","list","--limit","100"},
		{"npm","test","--","--watch"},
		{"npm","audit","--json"},
		{"pnpm","test","--reporter=json"},
		{"npx","vitest","--ui"},
		{"pip","list","--format=json"},
		{"pip","uninstall","requests"},
		{"pip","install","--progress-bar=on","requests"},
		{"python","-m","pip","install","--progress-bar=off","requests"},
	}
	for _,tc:=range cases {
		t.Run(strings.Join(tc," "),func(t *testing.T){
			m:=registry.Get(tc[0])
			if m==nil { t.Fatalf("unregistered builtin: %s",tc[0]) }
			plan:=testcontract.Plan(t,m,tc[1:])
			if plan.Mode!=contract.Inherit || !slices.Equal(plan.Args,tc[1:]) || len(plan.Env)!=0 {
				t.Fatalf("native invocation was changed: %+v",plan)
			}
		})
	}
}

func TestOrdinaryHumanReadableCommandsStillCapture(t *testing.T) {
	for _,tc:=range [][]string{
		{"go","test","./..."},
		{"git","status"},
		{"git","log"},
		{"git","diff","--cached"},
		{"ls"},
		{"grep","-rn","needle","src"},
		{"rg","needle","src"},
		{"find",".","-name","*.go"},
		{"tree","-L","2"},
		{"cargo","test"},
		{"pytest"},
		{"python","-m","pytest"},
		{"cat","main.go"},
		{"docker","ps"},
		{"kubectl","get","pods"},
		{"gh","pr","list"},
		{"npm","ci"},
		{"pip","install","requests"},
	} {
		t.Run(strings.Join(tc," "),func(t *testing.T){
			m:=registry.Get(tc[0])
			if m==nil || !testcontract.Captures(t,m,tc[1:]) {
				t.Fatal("human-readable command unexpectedly excluded")
			}
		})
	}
}

func TestExplicitExecutablePathAndStructuredBytesArePreserved(t *testing.T) {
	t.Setenv("HOME",t.TempDir())
	dir:=t.TempDir()
	decoy:=t.TempDir()
	calls:=filepath.Join(dir,"calls")
	decoyMarker:=filepath.Join(decoy,"called")
	t.Setenv("PATH",decoy+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("PRUNESH_TEST_CALLS",calls)
	t.Setenv("PRUNESH_TEST_DECOY",decoyMarker)
	if err:=os.WriteFile(filepath.Join(decoy,"git"),[]byte("#!/bin/sh\nprintf called > \"$PRUNESH_TEST_DECOY\"\nexit 91\n"),0755);err!=nil { t.Fatal(err) }
	actual:=filepath.Join(dir,"git")
	script:="#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$PRUNESH_TEST_CALLS\"\nprintf 'record\\000with\\000nul\\n'\n"
	if err:=os.WriteFile(actual,[]byte(script),0755);err!=nil { t.Fatal(err) }
	out:=captureStdout(t,func()int{return proxy.Run(actual,[]string{"status","--porcelain=v2","-z"})})
	if out!="record\x00with\x00nul\n" { t.Fatalf("native bytes changed: %q",out) }
	got,err:=os.ReadFile(calls)
	if err!=nil || string(got)!="status --porcelain=v2 -z\n" { t.Fatalf("target executed incorrectly: %q %v",got,err) }
	if _,err:=os.Stat(decoyMarker);!os.IsNotExist(err) { t.Fatalf("PATH executable used instead of explicit path: %v",err) }
	tr,err:=gain.Open()
	if err!=nil { t.Fatal(err) }
	defer tr.Close()
	s,err:=tr.GetSummary()
	if err!=nil || s.TotalCommands!=0 { t.Fatalf("native execution counted as compression: %+v %v",s,err) }
}

func TestGoExplicitJSONExecutesOnceWithoutFiltering(t *testing.T) {
	t.Setenv("HOME",t.TempDir())
	dir:=t.TempDir()
	calls:=filepath.Join(dir,"calls")
	t.Setenv("PATH",dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("PRUNESH_TEST_CALLS",calls)
	raw:="{\"Action\":\"pass\",\"Package\":\"example.com/pkg\"}\n"
	t.Setenv("PRUNESH_TEST_OUTPUT",raw)
	script:="#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$PRUNESH_TEST_CALLS\"\nprintf '%s' \"$PRUNESH_TEST_OUTPUT\"\n"
	if err:=os.WriteFile(filepath.Join(dir,"go"),[]byte(script),0755);err!=nil { t.Fatal(err) }
	args:=[]string{"test","-json","./..."}
	out:=captureStdout(t,func()int{return proxy.Run("go",args)})
	if out!=raw { t.Fatalf("Go JSON changed: %q",out) }
	got,err:=os.ReadFile(calls)
	if err!=nil || string(got)!=fmt.Sprintln(strings.Join(args," ")) { t.Fatalf("Go executed incorrectly: %q %v",got,err) }
}
