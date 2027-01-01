package main_test

import (
	"fmt"
	"path/filepath"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestFilterUninstallCLI(t *testing.T) {
	installTestDatePlugin(t)

	bin := buildBinary(t)
	cmd := exec.Command(bin, "plugin", "uninstall", "date")
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("plugin uninstall: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "uninstalled date") {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestPluginListShowsCommand(t *testing.T) {
	installTestDatePlugin(t)

	bin := buildBinary(t)
	cmd := exec.Command(bin, "plugin", "list")
	cmd.Env = os.Environ()
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	text := string(out)
	if !strings.Contains(text, "date") {
		t.Fatalf("expected plugin in list: %s", text)
	}
	if !strings.Contains(text, "example.com/date-extension") {
		t.Fatalf("expected Go origin in list: %s", text)
	}
}

func TestPluginInstallLocalCLI(t *testing.T) {
	root:=moduleRoot(t)
	home:=t.TempDir()
	dir:=t.TempDir()
	pkg:=filepath.Join(dir,"local extension")
	if err:=os.Mkdir(pkg,0755);err!=nil { t.Fatal(err) }
	mod:="module example.com/local-extension\n\ngo 1.26.1\n\nrequire github.com/prunesh/prunesh v0.0.0\nreplace github.com/prunesh/prunesh => "+fmt.Sprintf("%q",root)+"\n"
	if err:=os.WriteFile(filepath.Join(pkg,"go.mod"),[]byte(mod),0644);err!=nil { t.Fatal(err) }
	if err:=os.WriteFile(filepath.Join(pkg,"main.go"),[]byte(datePluginSrc),0644);err!=nil { t.Fatal(err) }
	bin:=buildBinary(t)
	t.Setenv("GOPROXY","off")
	t.Setenv("GOSUMDB","off")
	out,code:=runHome(t,bin,dir,home,"plugin","install","./local extension")
	if code!=0 || !strings.Contains(out,"installed date") { t.Fatalf("install: %d %s",code,out) }
	out,code=runHome(t,bin,dir,home,"date")
	if code!=0 || len(out)<20 || out[4]!='-' || out[7]!='-' { t.Fatalf("date: %d %q",code,out) }
	out,code=runHome(t,bin,dir,home,"plugin","uninstall","date")
	if code!=0 { t.Fatalf("uninstall: %d %s",code,out) }
	out,code=runHome(t,bin,dir,home,"plugin","list")
	if code!=0 || !strings.Contains(out,"no plugins installed") { t.Fatalf("list: %d %s",code,out) }
}
