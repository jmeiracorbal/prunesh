package pluginmanifest_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/prunesh/prunesh/internal/pluginmanifest"
)

func TestValidatePruneshCoreVersionMinPass(t *testing.T) {
	m := &pluginmanifest.Manifest{
		PruneshCoreVersion: pluginmanifest.PruneshCoreVersion{
			Version:    "0.10.0",
			Constraint: "min",
		},
	}
	if err := m.ValidatePruneshCoreVersion("0.10.0"); err != nil {
		t.Fatal(err)
	}
	if err := m.ValidatePruneshCoreVersion("0.11.0"); err != nil {
		t.Fatal(err)
	}
}

func TestValidatePruneshCoreVersionMinFail(t *testing.T) {
	m := &pluginmanifest.Manifest{
		PruneshCoreVersion: pluginmanifest.PruneshCoreVersion{
			Version:    "0.10.0",
			Constraint: "min",
		},
	}
	err := m.ValidatePruneshCoreVersion("0.9.0")
	if err == nil {
		t.Fatal("expected error for version below min")
	}
	if !strings.Contains(err.Error(), "< required min") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidatePruneshCoreVersionExactPass(t *testing.T) {
	m := &pluginmanifest.Manifest{
		PruneshCoreVersion: pluginmanifest.PruneshCoreVersion{
			Version:    "0.10.0",
			Constraint: "exact",
		},
	}
	if err := m.ValidatePruneshCoreVersion("0.10.0"); err != nil {
		t.Fatal(err)
	}
}

func TestValidatePruneshCoreVersionExactFail(t *testing.T) {
	m := &pluginmanifest.Manifest{
		PruneshCoreVersion: pluginmanifest.PruneshCoreVersion{
			Version:    "0.10.0",
			Constraint: "exact",
		},
	}
	err := m.ValidatePruneshCoreVersion("0.11.0")
	if err == nil {
		t.Fatal("expected error for exact mismatch")
	}
	if !strings.Contains(err.Error(), "!= required exact") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidatePruneshCoreVersionUnknownConstraint(t *testing.T) {
	m := &pluginmanifest.Manifest{
		PruneshCoreVersion: pluginmanifest.PruneshCoreVersion{
			Version:    "0.10.0",
			Constraint: "latest",
		},
	}
	err := m.ValidatePruneshCoreVersion("0.10.0")
	if err == nil {
		t.Fatal("expected error for unknown constraint")
	}
	if !strings.Contains(err.Error(), `unknown constraint "latest"`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateCommandEmpty(t *testing.T) {
	m := &pluginmanifest.Manifest{
		ID:       "prunesh/date",
		Command:  "",
		Contract: "subprocess/v1",
		PruneshCoreVersion: pluginmanifest.PruneshCoreVersion{
			Version:    "0.11.0",
			Constraint: "min",
		},
		Platforms: []string{"linux/amd64"},
	}
	err := m.Validate("0.11.0", "linux/amd64")
	if err == nil {
		t.Fatal("expected error for empty command")
	}
	if !strings.Contains(err.Error(), "command must not be empty") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidatePruneshCoreVersionMinPrereleaseBase(t *testing.T) {
	m := &pluginmanifest.Manifest{
		PruneshCoreVersion: pluginmanifest.PruneshCoreVersion{
			Version:    "0.11.0",
			Constraint: "min",
		},
	}
	if err := m.ValidatePruneshCoreVersion("0.11.0-beta.2"); err != nil {
		t.Fatal(err)
	}
}

func TestValidatePruneshCoreVersionMinPrereleaseBelowBase(t *testing.T) {
	m := &pluginmanifest.Manifest{
		PruneshCoreVersion: pluginmanifest.PruneshCoreVersion{
			Version:    "0.11.0",
			Constraint: "min",
		},
	}
	err := m.ValidatePruneshCoreVersion("0.10.0-beta.1")
	if err == nil {
		t.Fatal("expected error for pre-release below required base")
	}
}

func TestParseAndValidateManifest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, pluginmanifest.ManifestFileName)
	data := []byte("id = \"example/date\"\ncommand = \"date\"\ncontract = \"stdin/v2\"\nplatforms = [\"linux/amd64\"]\n[prunesh-core-version]\nversion = \"0.16.0\"\nconstraint = \"min\"\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := pluginmanifest.ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Validate("0.16.1", "linux/amd64"); err != nil {
		t.Fatal(err)
	}
	m.Contract = "stdin/v1"
	if err := m.Validate("0.16.1", "linux/amd64"); err == nil {
		t.Fatal("old protocol must be rejected")
	}
}
