package proxy_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/pluginregistry"
	"github.com/prunesh/prunesh/internal/proxy"
	"github.com/prunesh/prunesh/internal/shell"
)

// extensionSource implements the same public interface as the git builtin.
const extensionSource = `package main
import (
	"context"
	"errors"
	"os"
	"github.com/prunesh/prunesh/contract"
)
type module struct{}
func (module) Name() string { return "git" }
func (module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	f, err := os.OpenFile(os.Getenv("PRUNESH_TEST_PREPARES"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil { return contract.ExecutionPlan{}, err }
	if _, err := f.WriteString("prepare\n"); err != nil { f.Close(); return contract.ExecutionPlan{}, err }
	if err := f.Close(); err != nil { return contract.ExecutionPlan{}, err }
	if len(req.Args)>0 {
		switch req.Args[0] {
		case "prepare-error": return contract.ExecutionPlan{}, errors.New("prepare error")
		case "inherit": return contract.ExecutionPlan{Mode: contract.Inherit, Args: req.Args}, nil
		}
	}
	return contract.ExecutionPlan{Mode: contract.Capture, Args: append([]string{"extension"}, req.Args...)}, nil
}
func (module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	if len(req.Args)>1 && req.Args[1]=="filter-error" { return contract.FilterResult{}, errors.New("filter error") }
	return contract.FilterResult{Output: req.Output}, nil
}
func main() {
	if err := contract.Serve(context.Background(), module{}, os.Stdin, os.Stdout); err != nil { os.Exit(1) }
}
`

func TestExtensionOwnsCommandWithoutRetry(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "main.go")
	if err := os.WriteFile(source, []byte(extensionSource), 0o644); err != nil { t.Fatal(err) }
	binary := filepath.Join(dir, "extension")
	if out, err := exec.Command("go", "build", "-o", binary, source).CombinedOutput(); err != nil {
		t.Fatalf("build extension: %v\n%s", err, out)
	}
	for _, tc := range []struct {
		arg, wantArgs string
		wantCode int
		wantHook bool
		wantHookError bool
	}{
		{"push", "extension push\n", 0, true, false},
		{"inherit", "inherit\n", 0, true, false},
		{"prepare-error", "", 1, true, false},
		{"filter-error", "extension filter-error\n", 1, true, false},
	} {
		t.Run(tc.arg, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			db, err := pluginregistry.Open()
			if err != nil { t.Fatal(err) }
			err = db.Install(pluginregistry.Record{
				ID: "example/git", Module: "example/git", Version: "v1.0.0", Argv0: "git",
				Contract: contract.Protocol, BinaryPath: binary, ManifestPath: filepath.Join(dir,"prunesh.toml"), InstalledAt: time.Now(),
			})
			db.Close()
			if err != nil { t.Fatal(err) }
			targetDir := t.TempDir()
			invocations := filepath.Join(targetDir,"invocations")
			prepares := filepath.Join(targetDir, "prepares")
			t.Setenv("PRUNESH_TEST_PREPARES", prepares)
			t.Setenv("PATH", targetDir+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("PRUNESH_TEST_INVOCATIONS", invocations)
			script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$PRUNESH_TEST_INVOCATIONS\"\nprintf 'actual target output\\n'\n"
			if err := os.WriteFile(filepath.Join(targetDir,"git"), []byte(script), 0o755); err != nil { t.Fatal(err) }
			rewritten, changed, err := shell.Rewrite("git "+tc.arg, "prunesh")
			if changed != tc.wantHook || (err != nil) != tc.wantHookError {
				t.Fatalf("unexpected hook result: %q, %v, %v", rewritten, changed, err)
			}
			if _, err := os.Stat(prepares); !os.IsNotExist(err) {
				t.Fatalf("hook prepared the extension: %v", err)
			}
			if code := proxy.Run("git", []string{tc.arg}); code != tc.wantCode {
				t.Fatalf("exit %d, want %d",code,tc.wantCode)
			}
			prepared, err := os.ReadFile(prepares)
			if err != nil || string(prepared) != "prepare\n" {
				t.Fatalf("prepare count: %q, %v", prepared, err)
			}
			got, err := os.ReadFile(invocations)
			if tc.wantArgs == "" {
				if !os.IsNotExist(err) { t.Fatalf("target executed after prepare failed: %q, %v",got,err) }
			} else if err != nil || string(got)!=tc.wantArgs || strings.Count(string(got),"\n")!=1 {
				t.Fatalf("target invocation %q, error %v, expected %q", got,err,tc.wantArgs)
			}
		})
	}
}

func TestIncompatibleExtensionDoesNotFallBack(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	db, err := pluginregistry.Open()
	if err != nil { t.Fatal(err) }
	err = db.Install(pluginregistry.Record{
		ID:"example/git", Module:"example/git", Version:"v0.1.0", Argv0:"git",
		Contract:"stdin/v1", BinaryPath:"/nonexistent", ManifestPath:"/nonexistent", InstalledAt:time.Now(),
	})
	db.Close()
	if err != nil { t.Fatal(err) }
	dir := t.TempDir()
	marker := filepath.Join(dir,"executed")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("PRUNESH_TEST_MARKER", marker)
	if err := os.WriteFile(filepath.Join(dir,"git"), []byte("#!/bin/sh\nprintf executed > \"$PRUNESH_TEST_MARKER\"\n"),0o755); err != nil { t.Fatal(err) }
	if rewritten, changed, err := shell.Rewrite("git status", "prunesh"); err != nil || !changed || rewritten != "prunesh git status" {
		t.Fatalf("incompatible extension must still be routed: %q, %v, %v", rewritten, changed, err)
	}
	if code := proxy.Run("git", []string{"status"}); code != 1 { t.Fatal(fmt.Sprintf("exit %d, want 1",code)) }
	if _, err := os.Stat(marker); !os.IsNotExist(err) { t.Fatalf("builtin executed: %v",err) }
}
