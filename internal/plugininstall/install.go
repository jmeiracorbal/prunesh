// Package plugininstall compiles and activates extensions using Go.
package plugininstall

import (
	"debug/buildinfo"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/commandargs"
	"github.com/prunesh/prunesh/internal/pluginregistry"
	"github.com/prunesh/prunesh/internal/pluginsubprocess"
	"github.com/prunesh/prunesh/internal/registry"
)

var commandName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._+-]*$`)

// Install builds one Go executable, verifies its declaration, and atomically
// assigns it. The registry owns the stage and cleans it on every return.
func Install(origin string, replace bool) (rec *pluginregistry.Record, err error) {
	dir,target,err := source(origin)
	if err != nil { return nil,err }
	env,err := installEnv(dir,target)
	if err != nil { return nil,err }
	db,err := pluginregistry.OpenWrite()
	if err != nil { return nil,err }
	defer func() { err = errors.Join(err,db.Close()) }()
	defer func() {
		if cleanupErr := db.Collect(); cleanupErr != nil {
			err = errors.Join(err,fmt.Errorf("reconcile extension files: %w",cleanupErr))
		}
	}()
	stage,err := db.Stage()
	if err != nil { return nil,err }
	binDir,workDir := filepath.Join(stage,"bin"),filepath.Join(stage,"work")
	for _,path := range []string{binDir,workDir} {
		if err := os.Mkdir(path,0700); err != nil { return nil,err }
	}
	cmd := exec.Command("go","install",target)
	cmd.Dir = dir
	cmd.Env = append(env,"GOBIN="+binDir,"GOTMPDIR="+workDir,"GOOS="+runtime.GOOS,"GOARCH="+runtime.GOARCH)
	if out,err := cmd.CombinedOutput(); err != nil {
		return nil,fmt.Errorf("go install %s: %w\n%s",origin,err,out)
	}
	entries,err := os.ReadDir(binDir)
	if err != nil { return nil,err }
	if len(entries)!=1 || !entries[0].Type().IsRegular() {
		return nil,fmt.Errorf("origin must install exactly one Go executable")
	}
	binary := filepath.Join(binDir,entries[0].Name())
	info,err := buildinfo.ReadFile(binary)
	if err != nil { return nil,fmt.Errorf("read Go build metadata: %w",err) }
	if info.Path=="" || info.Main.Version=="" {
		return nil,fmt.Errorf("executable is missing Go package or version metadata")
	}
	desc,err := pluginsubprocess.Inspect(binary)
	if err != nil { return nil,fmt.Errorf("validate extension: %w",err) }
	if err := validateCommand(desc.Name); err != nil { return nil,err }
	prev,err := db.Active(desc.Name)
	if err != nil { return nil,err }
	if !replace && prev==nil && registry.Get(desc.Name)!=nil {
		return nil,fmt.Errorf("%q is a builtin; use --replace",desc.Name)
	}
	path,err := db.Publish(binary)
	if err != nil { return nil,err }
	record := pluginregistry.Record{
		Module:info.Path, Version:info.Main.Version, Argv0:desc.Name,
		Contract:contract.Protocol, BinaryPath:path, InstalledAt:time.Now(),
	}
	if err := db.Activate(record,replace); err != nil { return nil,err }
	active,err := db.Active(desc.Name)
	if err != nil { return nil,fmt.Errorf("extension activated but readback failed: %w",err) }
	return active,nil
}

func source(origin string) (dir, target string, err error) {
	if origin == "" || strings.HasPrefix(origin, "-") { return "", "", fmt.Errorf("extension origin is required") }
	if filepath.IsAbs(origin) || origin == "." || origin == ".." ||
		strings.HasPrefix(origin, "./") || strings.HasPrefix(origin, "../") ||
		strings.HasPrefix(origin, ".\\") || strings.HasPrefix(origin, "..\\") {
		dir, err := filepath.Abs(origin)
		if err != nil { return "", "", err }
		fi, err := os.Stat(dir)
		if err != nil { return "", "", err }
		if !fi.IsDir() { return "", "", fmt.Errorf("local origin must be a Go package directory") }
		return dir, ".", nil
	}
	pkg, version, ok := strings.Cut(origin, "@")
	if !ok || pkg == "" || version == "" || strings.Contains(version, "@") || strings.Contains(pkg, "...") {
		return "", "", fmt.Errorf("use a local package directory or a versioned Go package")
	}
	return "", origin, nil
}

func validateCommand(name string) error {
	if !commandName.MatchString(name) {
		return fmt.Errorf("extension name %q is not a command name", name)
	}
	if commandargs.Reserved(name) {
		return fmt.Errorf("%q is reserved by Prunesh", name)
	}
	return nil
}

