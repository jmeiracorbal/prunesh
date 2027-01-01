// Package pluginregistry persists installed external plugins in ~/.prunesh/plugins.db.
package pluginregistry

import (
	"crypto/sha256"
	"database/sql"
	"embed"
	"errors"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/prunesh/prunesh/internal/storage"
	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

var migrationFileRe = regexp.MustCompile(`^(\d{4})-[a-z0-9][a-z0-9-]*\.sql$`)

// expectedColumns lists the columns the plugins table must have after all migrations.
var expectedColumns = []string{"module", "version", "argv0", "contract", "binary_path", "installed_at"}

const metaDDL = `CREATE TABLE IF NOT EXISTS schema_migrations (
    version    TEXT PRIMARY KEY,
    checksum   TEXT NOT NULL DEFAULT '',
    dirty      INTEGER NOT NULL DEFAULT 0,
    applied_at TEXT NOT NULL DEFAULT (datetime('now'))
);`

// Record is one installed plugin.
type Record struct {
	Module       string
	Version      string
	Argv0        string
	Contract     string
	BinaryPath   string
	InstalledAt  time.Time
}

// DB owns the registry connection and the filesystem lease for its lifetime.
type DB struct {
	db *sql.DB
	lease *os.File
	root string
	writable bool
}

// Open provides a shared read session. Schema and layout upgrades happen once
// under the schema lock before any session can observe the new registry.
func Open() (*DB, error) { return open(false) }

// OpenWrite owns an exclusive mutation session and reconciles abandoned files.
func OpenWrite() (*DB, error) { return open(true) }

func open(write bool) (*DB, error) {
	dir, err := storage.Dir()
	if err != nil { return nil, err }
	lease, err := lockNamed(dir, "plugins.lock", write)
	if err != nil { return nil, err }
	store, err := openLocked(dir, lease, write)
	if err != nil { return nil, errors.Join(err, lease.Close()) }
	return store, nil
}

func openLocked(dir string, lease *os.File, write bool) (*DB, error) {
	schema, err := lockNamed(dir, "plugins-schema.lock", true)
	if err != nil { return nil, err }
	defer schema.Close()
	db, err := sql.Open("sqlite", filepath.Join(dir, "plugins.db"))
	if err != nil { return nil, err }
	store := &DB{db:db, lease:lease, root:filepath.Join(dir,"extensions"), writable:write}
	if err := applyMigrations(db); err != nil {
		return nil, errors.Join(fmt.Errorf("migrate plugins.db: %w", err), db.Close())
	}
	if err := store.migrateLegacy(filepath.Join(dir,"plugins")); err != nil {
		return nil, errors.Join(fmt.Errorf("migrate extension files: %w", err), db.Close())
	}
	if write {
		if err := store.Collect(); err != nil { return nil, errors.Join(err, db.Close()) }
	}
	return store,nil
}

func (d *DB) Close() error { return errors.Join(d.db.Close(), d.lease.Close()) }

func (d *DB) requireWrite() error {
	if !d.writable { return fmt.Errorf("extension registry requires a write session") }
	return nil
}

// Activate atomically assigns a single extension to a command.
// An existing extension may be updated from the same package; replacing another
// package requires explicit authorization.
func (d *DB) Activate(rec Record, replace bool) error {
	if err := d.requireWrite(); err != nil { return err }
	if rec.Module == "" || rec.Version == "" || rec.Argv0 == "" || rec.Contract == "" || rec.BinaryPath == "" {
		return fmt.Errorf("incomplete plugin record")
	}
	result, err := d.db.Exec(`
		INSERT INTO plugins (module, version, argv0, contract, binary_path, installed_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(argv0) DO UPDATE SET
			module=excluded.module,
			version=excluded.version,
			contract=excluded.contract,
			binary_path=excluded.binary_path,
			installed_at=CASE WHEN plugins.module=excluded.module AND plugins.version=excluded.version
				AND plugins.contract=excluded.contract AND plugins.binary_path=excluded.binary_path
				THEN plugins.installed_at ELSE excluded.installed_at END
		WHERE plugins.module=excluded.module OR ?
	`, rec.Module, rec.Version, rec.Argv0, rec.Contract, rec.BinaryPath, rec.InstalledAt.Unix(), replace)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("an extension already handles %q; use --replace", rec.Argv0)
	}
	return nil
}

// Uninstall removes the command's assignment without promoting another extension.
func (d *DB) Uninstall(command string) error {
	if err := d.requireWrite(); err != nil { return err }
	if command == "" {
		return fmt.Errorf("command is empty")
	}
	_, err := d.db.Exec(`DELETE FROM plugins WHERE argv0 = ?`, command)
	return err
}

type scanner interface {
	Scan(...any) error
}

func scanRecord(row scanner) (*Record, error) {
	var rec Record
	var ts int64
	if err := row.Scan(&rec.Module, &rec.Version, &rec.Argv0, &rec.Contract, &rec.BinaryPath, &ts); err != nil {
		return nil, err
	}
	rec.InstalledAt = time.Unix(ts, 0)
	return &rec, nil
}

// Active returns the single explicitly assigned external implementation.
func (d *DB) Active(argv0 string) (*Record, error) {
	rec, err := scanRecord(d.db.QueryRow(`
		SELECT module, version, argv0, contract, binary_path, installed_at
		FROM plugins WHERE argv0 = ?
	`, argv0))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return rec, err
}

func (d *DB) List() ([]Record, error) {
	rows, err := d.db.Query(`
		SELECT module, version, argv0, contract, binary_path, installed_at
		FROM plugins ORDER BY argv0
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		rec, err := scanRecord(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *rec)
	}
	return out, rows.Err()
}

// ── Migration runner ──────────────────────────────────────────────────────────

type migrationFile struct {
	version  string
	content  string
	checksum string
}

func applyMigrations(db *sql.DB) error {
	if _, err := db.Exec(metaDDL); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	files, err := loadMigrationFiles()
	if err != nil {
		return err
	}
	legacyChecksums, err := ensureMigrationMetadata(db)
	if err != nil {
		return err
	}
	if legacyChecksums {
		for _, f := range files {
			if _, err := db.Exec(`UPDATE schema_migrations SET checksum = ? WHERE version = ? AND checksum = ''`, f.checksum, f.version); err != nil {
				return fmt.Errorf("backfill migration %s checksum: %w", f.version, err)
			}
		}
	}
	for _, f := range files {
		var storedChecksum string
		var dirty int
		err := db.QueryRow(`SELECT checksum, dirty FROM schema_migrations WHERE version = ?`, f.version).
			Scan(&storedChecksum, &dirty)
		if err != nil && err != sql.ErrNoRows {
			return fmt.Errorf("check migration %s: %w", f.version, err)
		}
		if err == nil {
			// Already recorded — validate checksum and dirty flag.
			if dirty != 0 {
				// Crash mid-migration: re-apply since all SQL is idempotent.
				if err := runMigration(db, f); err != nil {
					return fmt.Errorf("re-apply dirty migration %s: %w", f.version, err)
				}
				continue
			}
			if storedChecksum != f.checksum {
				return fmt.Errorf("migration %s checksum changed (db=%s want=%s): do not edit applied migrations", f.version, storedChecksum, f.checksum)
			}
			continue
		}
		// Not yet applied.
		if err := runMigration(db, f); err != nil {
			return err
		}
	}
	return validateSchema(db)
}

// ensureMigrationMetadata upgrades the migration bookkeeping table created by
// older prunesh releases. Those releases recorded versions without checksums.
func ensureMigrationMetadata(db *sql.DB) (bool, error) {
	rows, err := db.Query(`PRAGMA table_info(schema_migrations)`)
	if err != nil {
		return false, fmt.Errorf("inspect schema_migrations: %w", err)
	}
	columns := map[string]bool{}
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, typ string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &typ, &notNull, &defaultValue, &primaryKey); err != nil {
			rows.Close()
			return false, fmt.Errorf("read schema_migrations columns: %w", err)
		}
		columns[name] = true
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return false, fmt.Errorf("read schema_migrations columns: %w", err)
	}
	if err := rows.Close(); err != nil {
		return false, fmt.Errorf("close schema_migrations columns: %w", err)
	}
	if !columns["version"] {
		return false, fmt.Errorf("schema invalid: schema_migrations.version missing")
	}

	legacyChecksums := !columns["checksum"]
	if legacyChecksums {
		if _, err := db.Exec(`ALTER TABLE schema_migrations ADD COLUMN checksum TEXT NOT NULL DEFAULT ''`); err != nil {
			return false, fmt.Errorf("add schema_migrations.checksum: %w", err)
		}
	}
	if !columns["dirty"] {
		if _, err := db.Exec(`ALTER TABLE schema_migrations ADD COLUMN dirty INTEGER NOT NULL DEFAULT 0`); err != nil {
			return false, fmt.Errorf("add schema_migrations.dirty: %w", err)
		}
	}
	return legacyChecksums, nil
}

func runMigration(db *sql.DB, f migrationFile) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin migration %s: %w", f.version, err)
	}
	defer tx.Rollback()
	shouldRun, err := guardPasses(tx, f.content)
	if err != nil {
		return fmt.Errorf("migration %s guard: %w", f.version, err)
	}
	if shouldRun {
		if _, err := tx.Exec(f.content); err != nil {
			return fmt.Errorf("apply migration %s: %w", f.version, err)
		}
	}
	if _, err := tx.Exec(`
		INSERT INTO schema_migrations (version, checksum, dirty) VALUES (?, ?, 0)
		ON CONFLICT(version) DO UPDATE SET checksum=excluded.checksum, dirty=0, applied_at=datetime('now')
	`, f.version, f.checksum); err != nil {
		return fmt.Errorf("record migration %s: %w", f.version, err)
	}
	return tx.Commit()
}

// validateSchema confirms the plugins table exists with all expected columns.
func validateSchema(db *sql.DB) error {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='plugins'`).Scan(&count); err != nil { return err }
	if count == 0 {
		return fmt.Errorf("schema invalid: plugins table missing")
	}
	rows, err := db.Query(`PRAGMA table_info(plugins)`)
	if err != nil {
		return fmt.Errorf("pragma table_info: %w", err)
	}
	defer rows.Close()
	cols := map[string]bool{}
	commandPK := false
	for rows.Next() {
		var cid int
		var name, typ string
		var notNull int
		var dflt any
		var pk int
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			return err
		}
		cols[name] = true
		if name == "argv0" && pk == 1 && notNull == 1 {
			commandPK = true
		} else if pk != 0 {
			return fmt.Errorf("schema invalid: unexpected primary key column %s", name)
		}
	}
	if !commandPK || len(cols) != len(expectedColumns) {
		return fmt.Errorf("schema invalid: expected a single command primary key and current columns")
	}
	for _, col := range expectedColumns {
		if !cols[col] {
			return fmt.Errorf("schema invalid: plugins.%s missing", col)
		}
	}
	return rows.Err()
}

func loadMigrationFiles() ([]migrationFile, error) {
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("read embedded migrations: %w", err)
	}
	var files []migrationFile
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		if !migrationFileRe.MatchString(entry.Name()) {
			return nil, fmt.Errorf("invalid migration filename %q", entry.Name())
		}
		content, err := fs.ReadFile(migrationsFS, "migrations/"+entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read migration %s: %w", entry.Name(), err)
		}
		sum := sha256.Sum256(content)
		files = append(files, migrationFile{
			version:  entry.Name()[:4],
			content:  string(content),
			checksum: "sha256:" + hex.EncodeToString(sum[:]),
		})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].version < files[j].version })
	return files, nil
}

// guardPasses evaluates the optional -- prunesh:when-table-exists <table> guard.
// If no guard is present, the migration always runs.
func guardPasses(db *sql.Tx, content string) (bool, error) {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "-- prunesh:when-table-exists ") {
			continue
		}
		table := strings.TrimSpace(strings.TrimPrefix(line, "-- prunesh:when-table-exists "))
		if table == "" {
			return false, fmt.Errorf("invalid guard: empty table name")
		}
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&count); err != nil { return false, err }
		return count > 0, nil
	}
	return true, nil
}
