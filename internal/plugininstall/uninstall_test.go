package plugininstall_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/prunesh/prunesh/internal/plugininstall"
	"github.com/prunesh/prunesh/internal/pluginregistry"
	_ "github.com/prunesh/prunesh/plugins/git"
)

const sourceTemplate = `package main
import (
	"context"
	"fmt"
	"os"
	"github.com/prunesh/prunesh/contract"
)
type module struct{}
func (module) Name() string { return %q }
func (module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	return contract.ExecutionPlan{Mode: contract.Capture, Args: req.Args}, nil
}
func (module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	return contract.FilterResult{Output: req.Output}, nil
}
func main() {
	if err := contract.Serve(context.Background(), module{}, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
`

func localSource(t *testing.T, pkg, name string) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil { t.Fatal(err) }
	dir := t.TempDir()
	mod := "module "+pkg+"\n\ngo 1.26.1\n\nrequire github.com/prunesh/prunesh v0.0.0\nreplace github.com/prunesh/prunesh => "+fmt.Sprintf("%q",root)+"\n"
	if err := os.WriteFile(filepath.Join(dir,"go.mod"), []byte(mod),0644); err != nil { t.Fatal(err) }
	if err := os.WriteFile(filepath.Join(dir,"main.go"), []byte(fmt.Sprintf(sourceTemplate,name)),0644); err != nil { t.Fatal(err) }
	return dir
}

func active(t *testing.T, command string) *pluginregistry.Record {
	t.Helper()
	db, err := pluginregistry.Open()
	if err != nil { t.Fatal(err) }
	defer db.Close()
	rec, err := db.Active(command)
	if err != nil { t.Fatal(err) }
	return rec
}

func TestLocalInstallReplaceUninstall(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME",home)
	t.Setenv("GOPROXY","off")
	t.Setenv("GOSUMDB","off")
	first := localSource(t,"example.com/first","date")
	second := localSource(t,"example.com/second","date")
	old, err := plugininstall.Install(first,false)
	if err != nil { t.Fatal(err) }
	if old.Argv0!="date" || old.Module!="example.com/first" { t.Fatalf("metadata: %+v",old) }
	if _,err := os.Stat(filepath.Join(first,"prunesh.toml")); !os.IsNotExist(err) { t.Fatal("manifest unexpectedly created") }
	repeat,err:=plugininstall.Install(first,false)
	if err!=nil || repeat.BinaryPath!=old.BinaryPath || !repeat.InstalledAt.Equal(old.InstalledAt) { t.Fatalf("repeat: %+v, %v",repeat,err) }
	if _,err:=plugininstall.Install(second,false);err==nil || !strings.Contains(err.Error(),"--replace") { t.Fatalf("implicit replace: %v",err) }
	if got:=active(t,"date");got==nil || got.BinaryPath!=old.BinaryPath { t.Fatalf("active changed: %+v",got) }
	updated,err:=plugininstall.Install(second,true)
	if err!=nil { t.Fatal(err) }
	if updated.Module!="example.com/second" { t.Fatalf("updated: %+v",updated) }
	if _,err:=os.Stat(old.BinaryPath);!os.IsNotExist(err) { t.Fatalf("old executable remains: %v",err) }
	for i:=0;i<2;i++ { if err:=plugininstall.Uninstall("date");err!=nil { t.Fatal(err) } }
	if active(t,"date")!=nil { t.Fatal("previous extension promoted") }
	if _,err:=os.Stat(filepath.Join(home,".prunesh","extensions"));!os.IsNotExist(err) { t.Fatalf("artifacts remain: %v",err) }
}

func TestBuiltinRequiresExplicitReplace(t *testing.T) {
	t.Setenv("HOME",t.TempDir())
	t.Setenv("GOPROXY","off")
	t.Setenv("GOSUMDB","off")
	dir:=localSource(t,"example.com/custom-git","git")
	if _,err:=plugininstall.Install(dir,false);err==nil || !strings.Contains(err.Error(),"--replace") { t.Fatalf("builtin override accepted: %v",err) }
	if active(t,"git")!=nil { t.Fatal("builtin was overridden") }
	rec,err:=plugininstall.Install(dir,true)
	if err!=nil || rec.Argv0!="git" { t.Fatalf("replace: %+v, %v",rec,err) }
	if _,err:=plugininstall.Install(dir,false);err!=nil { t.Fatal(err) }
	if err:=plugininstall.Uninstall("git");err!=nil { t.Fatal(err) }
	if active(t,"git")!=nil { t.Fatal("external assignment survives uninstall") }
}

func TestInvalidExtensionDoesNotChangeAssignment(t *testing.T) {
	t.Setenv("HOME",t.TempDir())
	t.Setenv("GOPROXY","off")
	t.Setenv("GOSUMDB","off")
	dir:=localSource(t,"example.com/valid","date")
	old,err:=plugininstall.Install(dir,false)
	if err!=nil { t.Fatal(err) }
	if err:=os.WriteFile(filepath.Join(dir,"main.go"),[]byte("package main\nfunc main() {}\n"),0644);err!=nil { t.Fatal(err) }
	if _,err:=plugininstall.Install(dir,true);err==nil { t.Fatal("invalid extension installed") }
	got:=active(t,"date")
	if got==nil || got.BinaryPath!=old.BinaryPath { t.Fatalf("assignment changed: %+v",got) }
	if _,err:=os.Stat(old.BinaryPath);err!=nil { t.Fatal(err) }
}

func TestUninstallWaitsForInvocation(t *testing.T) {
	t.Setenv("HOME",t.TempDir())
	t.Setenv("GOPROXY","off")
	t.Setenv("GOSUMDB","off")
	dir:=localSource(t,"example.com/leased","date")
	rec,err:=plugininstall.Install(dir,false)
	if err!=nil { t.Fatal(err) }
	lease,err:=pluginregistry.Open()
	if err!=nil { t.Fatal(err) }
	done:=make(chan error,1)
	go func(){done<-plugininstall.Uninstall("date")}()
	select {
	case err:=<-done: lease.Close(); t.Fatalf("uninstall ignored invocation lease: %v",err)
	case <-time.After(100*time.Millisecond):
	}
	if _,err:=os.Stat(rec.BinaryPath);err!=nil { lease.Close(); t.Fatal(err) }
	if err:=lease.Close();err!=nil { t.Fatal(err) }
	select {
	case err:=<-done: if err!=nil { t.Fatal(err) }
	case <-time.After(5*time.Second): t.Fatal("uninstall did not finish")
	}
	if _,err:=os.Stat(rec.BinaryPath);!os.IsNotExist(err) { t.Fatalf("executable remains: %v",err) }
}

func TestInstallDoesNotCallPrepareOrFilter(t *testing.T) {
	t.Setenv("HOME",t.TempDir())
	t.Setenv("GOPROXY","off")
	t.Setenv("GOSUMDB","off")
	dir:=localSource(t,"example.com/no-probe","date")
	src:=fmt.Sprintf(sourceTemplate,"date")
	src=strings.Replace(src,"return contract.ExecutionPlan{Mode: contract.Capture, Args: req.Args}, nil","panic(\"Prepare must not run during installation\")",1)
	src=strings.Replace(src,"return contract.FilterResult{Output: req.Output}, nil","panic(\"Filter must not run during installation\")",1)
	if err:=os.WriteFile(filepath.Join(dir,"main.go"),[]byte(src),0644);err!=nil { t.Fatal(err) }
	if _,err:=plugininstall.Install(dir,false);err!=nil { t.Fatal(err) }
}

func TestListIsReadOnlyAndMutationReconcilesArtifacts(t *testing.T) {
	home:=t.TempDir()
	t.Setenv("HOME",home)
	t.Setenv("GOPROXY","off")
	t.Setenv("GOSUMDB","off")
	dir:=localSource(t,"example.com/recover","date")
	rec,err:=plugininstall.Install(dir,false)
	if err!=nil { t.Fatal(err) }
	orphan:=filepath.Join(filepath.Dir(rec.BinaryPath),".install-interrupted")
	if err:=os.WriteFile(orphan,[]byte("partial"),0600);err!=nil { t.Fatal(err) }
	recs,err:=plugininstall.List()
	if err!=nil || len(recs)!=1 { t.Fatalf("list: %+v, %v",recs,err) }
	if _,err:=os.Stat(orphan);err!=nil { t.Fatalf("list changed storage: %v",err) }
	abandoned:=filepath.Join(filepath.Dir(rec.BinaryPath),".stage-interrupted","work")
	if err:=os.MkdirAll(abandoned,0700);err!=nil { t.Fatal(err) }
	if err:=os.WriteFile(filepath.Join(abandoned,"partial"),[]byte("abandoned"),0600);err!=nil { t.Fatal(err) }
	if _,err:=plugininstall.Install(dir,false);err!=nil { t.Fatal(err) }
	if _,err:=os.Stat(orphan);!os.IsNotExist(err) { t.Fatalf("orphan survives mutation: %v",err) }
	if _,err:=os.Stat(filepath.Dir(abandoned));!os.IsNotExist(err) { t.Fatalf("abandoned stage survives mutation: %v",err) }
	if _,err:=os.Stat(rec.BinaryPath);err!=nil { t.Fatal(err) }
}

func TestFailedBuildLeavesNoStagingArtifacts(t *testing.T) {
	home:=t.TempDir()
	t.Setenv("HOME",home)
	t.Setenv("GOPROXY","off")
	t.Setenv("GOSUMDB","off")
	stageRoot:=t.TempDir()
	t.Setenv("TMPDIR",stageRoot)
	t.Setenv("TMP",stageRoot)
	t.Setenv("TEMP",stageRoot)
	dir:=localSource(t,"example.com/broken","date")
	if err:=os.WriteFile(filepath.Join(dir,"main.go"),[]byte("package main\nthis does not compile\n"),0644);err!=nil { t.Fatal(err) }
	if _,err:=plugininstall.Install(dir,false);err==nil { t.Fatal("failed build accepted") }
	entries,err:=os.ReadDir(stageRoot)
	if err!=nil { t.Fatal(err) }
	for _,entry:=range entries {
		if strings.HasPrefix(entry.Name(),"prunesh-install-") {
			t.Fatalf("staging directory remains: %s",entry.Name())
		}
	}
	if _,err:=os.Stat(filepath.Join(home,".prunesh","extensions"));!os.IsNotExist(err) { t.Fatalf("managed staging remains: %v",err) }
	if active(t,"date")!=nil { t.Fatal("failed build registered") }
}

func TestReservedCommandCannotBeInstalled(t *testing.T) {
	home:=t.TempDir()
	t.Setenv("HOME",home)
	t.Setenv("GOPROXY","off")
	t.Setenv("GOSUMDB","off")
	dir:=localSource(t,"example.com/reserved","plugin")
	if _,err:=plugininstall.Install(dir,true);err==nil || !strings.Contains(err.Error(),"reserved") { t.Fatalf("reserved command accepted: %v",err) }
	if _,err:=os.Stat(filepath.Join(home,".prunesh","extensions"));!os.IsNotExist(err) { t.Fatalf("reserved command left artifacts: %v",err) }
}
