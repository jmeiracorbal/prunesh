// Package plugininstall compiles and activates extensions using Go.
package plugininstall

import (
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/pluginregistry"
	"github.com/prunesh/prunesh/internal/pluginsubprocess"
	"github.com/prunesh/prunesh/internal/registry"
	"github.com/prunesh/prunesh/internal/storage"
)

var commandName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._+-]*$`)

// Install compiles exactly one Go main package, verifies its contract and
// atomically publishes its assignment. Local paths require no remote origin.
func Install(origin string, replace bool) (rec *pluginregistry.Record, err error) {
	dir, target, err := source(origin)
	if err != nil { return nil, err }
	stage, err := os.MkdirTemp("", "prunesh-install-")
	if err != nil { return nil, err }
	defer func() { err = errors.Join(err, os.RemoveAll(stage)) }()

	cmd := exec.Command("go", "install", target)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOBIN="+stage, "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("go install %s: %w\n%s", origin, err, out)
	}
	entries, err := os.ReadDir(stage)
	if err != nil { return nil, err }
	if len(entries) != 1 || !entries[0].Type().IsRegular() {
		return nil, fmt.Errorf("origin must install exactly one Go executable")
	}
	binary := filepath.Join(stage, entries[0].Name())
	info, err := buildinfo.ReadFile(binary)
	if err != nil { return nil, fmt.Errorf("read Go build metadata: %w", err) }
	if info.Path == "" || info.Main.Version == "" {
		return nil, fmt.Errorf("executable is missing Go package or version metadata")
	}
	desc, err := pluginsubprocess.Inspect(binary)
	if err != nil { return nil, fmt.Errorf("validate extension: %w", err) }
	if err := validateCommand(desc.Name); err != nil { return nil, err }

	lease, err := pluginregistry.Lock(true)
	if err != nil { return nil, err }
	defer lease.Close()
	db, err := pluginregistry.Open()
	if err != nil { return nil, err }
	defer db.Close()
	if err := collect(db); err != nil { return nil, err }
	prev, err := db.Active(desc.Name)
	if err != nil { return nil, err }
	if !replace && prev == nil && registry.Get(desc.Name) != nil {
		return nil, fmt.Errorf("%q is a builtin; use --replace", desc.Name)
	}
	path, err := publish(binary)
	if err != nil { return nil, errors.Join(err, collect(db)) }
	record := pluginregistry.Record{
		Module: info.Path, Version: info.Main.Version, Argv0: desc.Name,
		Contract: contract.Protocol, BinaryPath: path, InstalledAt: time.Now(),
	}
	if err := db.Activate(record, replace); err != nil {
		return nil, errors.Join(err, collect(db))
	}
	// The committed assignment owns the new artifact. Old artifacts may now
	// be removed because no external invocation can hold a shared lease.
	active, err := db.Active(desc.Name)
	if err != nil { return nil, fmt.Errorf("extension activated but readback failed: %w", err) }
	if err := collect(db); err != nil { return active, fmt.Errorf("extension activated but cleanup failed: %w", err) }
	return active, nil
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
	switch strings.ToLower(name) {
	case "prunesh", "init", "version", "hook-pre", "hook-post", "json-merge", "mcp-scan", "gain", "update", "plugin":
		return fmt.Errorf("%q is reserved by Prunesh", name)
	}
	return nil
}

func digest(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil { return "", err }
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil { return "", err }
	return hex.EncodeToString(h.Sum(nil)), nil
}

// publish stores a complete, synced executable under its content digest. An
// identical reinstall reuses the artifact; no live executable is overwritten.
func publish(binary string) (path string, err error) {
	sum, err := digest(binary)
	if err != nil { return "", err }
	base, err := storage.Dir()
	if err != nil { return "", err }
	root := filepath.Join(base, "extensions")
	if err := os.MkdirAll(root, 0700); err != nil { return "", err }
	fi, err := os.Lstat(root)
	if err != nil || !fi.IsDir() { return "", fmt.Errorf("invalid extension directory: %s", root) }
	name := sum
	if runtime.GOOS == "windows" { name += ".exe" }
	path = filepath.Join(root, name)
	if existing, err := os.Lstat(path); err == nil {
		if !existing.Mode().IsRegular() { return "", fmt.Errorf("invalid stored executable %s", path) }
		actual, err := digest(path)
		if err != nil { return "", err }
		if actual != sum { return "", fmt.Errorf("stored extension checksum mismatch") }
		return path, nil
	} else if !os.IsNotExist(err) { return "", err }
	in, err := os.Open(binary)
	if err != nil { return "", err }
	defer in.Close()
	tmp, err := os.CreateTemp(root, ".install-")
	if err != nil { return "", err }
	tmpName := tmp.Name()
	defer func() {
		if closeErr := tmp.Close(); closeErr != nil && !errors.Is(closeErr, os.ErrClosed) { err = errors.Join(err, closeErr) }
		if removeErr := os.Remove(tmpName); removeErr != nil && !os.IsNotExist(removeErr) { err = errors.Join(err, removeErr) }
	}()
	if _, err := io.Copy(tmp, in); err != nil { return "", err }
	if err := tmp.Chmod(0700); err != nil { return "", err }
	if err := tmp.Sync(); err != nil { return "", err }
	if err := tmp.Close(); err != nil { return "", err }
	actual, err := digest(tmpName)
	if err != nil { return "", err }
	if actual != sum { return "", fmt.Errorf("extension changed during publication") }
	if err := os.Rename(tmpName, path); err != nil { return "", err }
	return path, nil
}
