package pluginregistry_test

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/prunesh/prunesh/internal/pluginregistry"
	_ "modernc.org/sqlite"
)

func TestExplicitAssignment(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	db, err := pluginregistry.Open()
	if err != nil { t.Fatal(err) }
	defer db.Close()
	first := pluginregistry.Record{
		Module: "example.com/first", Version: "v0.1.0", Argv0: "date",
		Contract: "stdin/v2", BinaryPath: "/tmp/first", InstalledAt: time.Unix(1000, 0),
	}
	if err := db.Activate(first, false); err != nil { t.Fatal(err) }
	repeat := first
	repeat.InstalledAt = time.Unix(2000, 0)
	if err := db.Activate(repeat, false); err != nil { t.Fatal(err) }
	active, err := db.Active("date")
	if err != nil || active == nil || !active.InstalledAt.Equal(first.InstalledAt) { t.Fatalf("idempotent assignment: %+v, %v", active, err) }
	second := first
	second.Module, second.BinaryPath = "example.com/second", "/tmp/second"
	if err := db.Activate(second, false); err == nil { t.Fatal("implicit replacement accepted") }
	active, err = db.Active("date")
	if err != nil || active == nil || active.Module != first.Module { t.Fatalf("active changed: %+v, %v", active, err) }
	if err := db.Activate(second, true); err != nil { t.Fatal(err) }
	records, err := db.List()
	if err != nil || len(records) != 1 || records[0].Module != second.Module { t.Fatalf("assignment: %+v, %v", records, err) }
	for i := 0; i < 2; i++ {
		if err := db.Uninstall("date"); err != nil { t.Fatal(err) }
	}
	active, err = db.Active("date")
	if err != nil || active != nil { t.Fatalf("uninstall promoted an old extension: %+v, %v", active, err) }
}

func TestMigrateFromFiltersTable(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	// Build a pre-migration DB that only has the old `filters` table.
	dbDir := filepath.Join(home, ".prunesh")
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		t.Fatal(err)
	}
	legacyDB, err := sql.Open("sqlite", filepath.Join(dbDir, "plugins.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = legacyDB.Exec(`
		CREATE TABLE filters (
			id TEXT PRIMARY KEY, module TEXT NOT NULL, version TEXT NOT NULL,
			argv0 TEXT NOT NULL, contract TEXT NOT NULL,
			binary_path TEXT NOT NULL, manifest_path TEXT NOT NULL,
			installed_at INTEGER NOT NULL
		);
		INSERT INTO filters VALUES ('prunesh/date','github.com/prunesh/date','v0.1.0','date','stdin/v1','/tmp/date','/tmp/prunesh.toml',1000);
	`)
	legacyDB.Close()
	if err != nil {
		t.Fatal(err)
	}

	db, err := pluginregistry.Open()
	if err != nil {
		t.Fatalf("Open after legacy seed: %v", err)
	}
	defer db.Close()

	recs, err := db.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 1 || recs[0].Argv0 != "date" {
		t.Fatalf("expected 1 migrated plugin, got %+v", recs)
	}
}

func TestMigrateLegacyMigrationMetadata(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	dbDir := filepath.Join(home, ".prunesh")
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		t.Fatal(err)
	}
	legacyDB, err := sql.Open("sqlite", filepath.Join(dbDir, "plugins.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = legacyDB.Exec(`
		CREATE TABLE schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TEXT NOT NULL DEFAULT (datetime('now'))
		);
		INSERT INTO schema_migrations (version) VALUES ('0001'), ('0002');
		CREATE TABLE plugins (
			id TEXT PRIMARY KEY, module TEXT NOT NULL, version TEXT NOT NULL,
			argv0 TEXT NOT NULL, contract TEXT NOT NULL,
			binary_path TEXT NOT NULL, manifest_path TEXT NOT NULL,
			installed_at INTEGER NOT NULL
		);
		INSERT INTO plugins VALUES ('prunesh/date','github.com/prunesh/date','v0.2.0','date','stdin/v1','/tmp/date','/tmp/prunesh.toml',1000);
	`)
	if closeErr := legacyDB.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		t.Fatal(err)
	}

	db, err := pluginregistry.Open()
	if err != nil {
		t.Fatalf("Open after legacy metadata seed: %v", err)
	}
	recs, err := db.List()
	if err != nil {
		db.Close()
		t.Fatal(err)
	}
	if len(recs) != 1 || recs[0].Argv0 != "date" {
		db.Close()
		t.Fatalf("expected existing plugin to survive metadata upgrade, got %+v", recs)
	}
	db.Close()

	// Opening again confirms the upgrade is idempotent.
	db, err = pluginregistry.Open()
	if err != nil {
		t.Fatalf("reopen upgraded metadata: %v", err)
	}
	db.Close()
}

func TestDirtyMigrationIsReapplied(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	// Simulate a crash: DB has the plugins table but migration 0001 is marked dirty.
	dbDir := filepath.Join(home, ".prunesh")
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		t.Fatal(err)
	}
	rawDB, err := sql.Open("sqlite", filepath.Join(dbDir, "plugins.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = rawDB.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY, checksum TEXT NOT NULL DEFAULT '',
			dirty INTEGER NOT NULL DEFAULT 0,
			applied_at TEXT NOT NULL DEFAULT (datetime('now'))
		);
		CREATE TABLE IF NOT EXISTS plugins (
			id TEXT PRIMARY KEY, module TEXT NOT NULL, version TEXT NOT NULL,
			argv0 TEXT NOT NULL, contract TEXT NOT NULL,
			binary_path TEXT NOT NULL, manifest_path TEXT NOT NULL,
			installed_at INTEGER NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_plugins_argv0 ON plugins(argv0, installed_at);
		INSERT INTO schema_migrations (version, checksum, dirty) VALUES ('0001', 'sha256:dummy', 1);
	`)
	rawDB.Close()
	if err != nil {
		t.Fatal(err)
	}

	// Open should recover: re-apply the dirty migration (idempotent) and clear dirty.
	db, err := pluginregistry.Open()
	if err != nil {
		t.Fatalf("Open after dirty migration: %v", err)
	}
	db.Close()
}

func TestChecksumMismatchErrors(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	// Simulate a migration that was applied with a different checksum.
	dbDir := filepath.Join(home, ".prunesh")
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		t.Fatal(err)
	}
	rawDB, err := sql.Open("sqlite", filepath.Join(dbDir, "plugins.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = rawDB.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY, checksum TEXT NOT NULL DEFAULT '',
			dirty INTEGER NOT NULL DEFAULT 0,
			applied_at TEXT NOT NULL DEFAULT (datetime('now'))
		);
		CREATE TABLE IF NOT EXISTS plugins (
			id TEXT PRIMARY KEY, module TEXT NOT NULL, version TEXT NOT NULL,
			argv0 TEXT NOT NULL, contract TEXT NOT NULL,
			binary_path TEXT NOT NULL, manifest_path TEXT NOT NULL,
			installed_at INTEGER NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_plugins_argv0 ON plugins(argv0, installed_at);
		INSERT INTO schema_migrations (version, checksum, dirty) VALUES ('0001', 'sha256:wrong', 0);
		INSERT INTO schema_migrations (version, checksum, dirty) VALUES ('0002', 'sha256:wrong', 0);
	`)
	rawDB.Close()
	if err != nil {
		t.Fatal(err)
	}

	_, err = pluginregistry.Open()
	if err == nil {
		t.Fatal("expected checksum mismatch error")
	}
	if !strings.Contains(err.Error(), "checksum changed") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestMigrationConsolidatesLegacyStack(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".prunesh")
	if err := os.MkdirAll(dir, 0755); err != nil { t.Fatal(err) }
	raw, err := sql.Open("sqlite", filepath.Join(dir, "plugins.db"))
	if err != nil { t.Fatal(err) }
	_, err = raw.Exec(`
		CREATE TABLE plugins (id TEXT PRIMARY KEY, module TEXT NOT NULL, version TEXT NOT NULL,
		argv0 TEXT NOT NULL, contract TEXT NOT NULL, binary_path TEXT NOT NULL,
		manifest_path TEXT NOT NULL, installed_at INTEGER NOT NULL);
		INSERT INTO plugins VALUES ('older/date','example.com/older','v1.0.0','date','stdin/v1','/tmp/older','/tmp/manifest',1000);
		INSERT INTO plugins VALUES ('newer/date','example.com/newer','v1.0.0','date','stdin/v2','/tmp/newer','/tmp/manifest',2000);
	`)
	raw.Close()
	if err != nil { t.Fatal(err) }
	db, err := pluginregistry.Open()
	if err != nil { t.Fatal(err) }
	defer db.Close()
	records, err := db.List()
	if err != nil || len(records) != 1 || records[0].Module != "example.com/newer" { t.Fatalf("migration: %+v, %v", records, err) }
	if err := db.Uninstall("date"); err != nil { t.Fatal(err) }
	active, err := db.Active("date")
	if err != nil || active != nil { t.Fatalf("legacy promotion: %+v, %v", active, err) }
}
