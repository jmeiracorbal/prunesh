package plugininstall_test

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/prunesh/prunesh/internal/plugininstall"
)

// writeModule creates a minimal standard file-based Go module proxy fixture.
// The installer uses the same go install package@version path as any server.
func writeModule(t *testing.T, proxy, module, version string, files map[string][]byte) {
	t.Helper()
	dir:=filepath.Join(proxy,filepath.FromSlash(module),"@v")
	if err:=os.MkdirAll(dir,0755);err!=nil { t.Fatal(err) }
	info,err:=json.Marshal(map[string]string{"Version":version,"Time":"2026-01-01T00:00:00Z"})
	if err!=nil { t.Fatal(err) }
	for name,data:=range map[string][]byte{version+".info":info,version+".mod":files["go.mod"],"list":[]byte(version+"\n")} {
		if err:=os.WriteFile(filepath.Join(dir,name),data,0644);err!=nil { t.Fatal(err) }
	}
	file,err:=os.Create(filepath.Join(dir,version+".zip"))
	if err!=nil { t.Fatal(err) }
	w:=zip.NewWriter(file)
	for name,data:=range files {
		entry,err:=w.Create(module+"@"+version+"/"+name)
		if err!=nil { t.Fatal(err) }
		if _,err:=entry.Write(data);err!=nil { t.Fatal(err) }
	}
	if err:=w.Close();err!=nil { t.Fatal(err) }
	if err:=file.Close();err!=nil { t.Fatal(err) }
}

func TestRemoteVersionedPackageThroughGoProxy(t *testing.T) {
	t.Setenv("HOME",t.TempDir())
	cache := t.TempDir()
	t.Setenv("GOMODCACHE", cache)
	// Go module directories are read-only by default. Clean the isolated cache
	// with the Go toolchain before testing.TempDir removes its parent.
	t.Cleanup(func() {
		cmd := exec.Command("go", "clean", "-modcache")
		cmd.Env = append(os.Environ(), "GOMODCACHE="+cache)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("clean isolated module cache: %v\n%s", err, out)
		}
	})
	t.Setenv("GOSUMDB","off")
	t.Setenv("GOPRIVATE","")
	t.Setenv("GONOPROXY","")
	t.Setenv("GONOSUMDB","")
	t.Setenv("GOWORK","off")
	t.Setenv("GOFLAGS","")
	proxy:=t.TempDir()
	t.Setenv("GOPROXY",(&url.URL{Scheme:"file",Path:filepath.ToSlash(proxy)}).String())
	core:="github.com/prunesh/prunesh"
	files:=map[string][]byte{"go.mod":[]byte("module "+core+"\n\ngo 1.26.1\n")}
	for _,name:=range []string{"contract.go","protocol.go","wire.go"} {
		data,err:=os.ReadFile(filepath.Join("..","..","contract",name))
		if err!=nil { t.Fatal(err) }
		files["contract/"+name]=data
	}
	writeModule(t,proxy,core,"v0.0.0",files)
	module:="example.com/remote-extension"
	version:="v1.2.3"
	writeModule(t,proxy,module,version,map[string][]byte{
		"go.mod":[]byte("module "+module+"\n\ngo 1.26.1\n\nrequire "+core+" v0.0.0\n"),
		"main.go":[]byte(fmt.Sprintf(sourceTemplate,"date")),
	})
	rec,err:=plugininstall.Install(module+"@"+version,false)
	if err!=nil { t.Fatal(err) }
	if rec.Module!=module || rec.Version!=version || rec.Argv0!="date" { t.Fatalf("Go metadata: %+v",rec) }
	if _,err:=os.Stat(rec.BinaryPath);err!=nil { t.Fatal(err) }
	if err:=plugininstall.Uninstall("date");err!=nil { t.Fatal(err) }
}
