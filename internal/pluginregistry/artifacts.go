package pluginregistry

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func (d *DB) ensureRoot() error {
	if err := os.MkdirAll(d.root,0700); err != nil { return err }
	fi,err := os.Lstat(d.root)
	if err != nil { return err }
	if !fi.IsDir() { return fmt.Errorf("invalid extension directory: %s",d.root) }
	return nil
}

// Stage is owned by an exclusive session. All intermediate executables live
// inside the registry's managed directory, not in unrelated temporary paths.
func (d *DB) Stage() (string,error) {
	if err := d.requireWrite(); err != nil { return "",err }
	if err := d.ensureRoot(); err != nil { return "",err }
	return os.MkdirTemp(d.root,".stage-")
}

func (d *DB) Publish(binary string) (string,error) {
	if err := d.requireWrite(); err != nil { return "",err }
	return d.publish(binary)
}

// Collect reconciles the canonical directory against committed assignments.
// No active executable is removed. Abandoned stages and empty directories are
// removed during the next mutation, including after an interrupted process.
func (d *DB) Collect() error {
	if err := d.requireWrite(); err != nil { return err }
	records,err := d.List()
	if err != nil { return err }
	return d.collect(records)
}

func (d *DB) collect(records []Record) error {
	fi,err := os.Lstat(d.root)
	if os.IsNotExist(err) { return nil }
	if err != nil { return err }
	if !fi.IsDir() { return fmt.Errorf("invalid extension directory: %s",d.root) }
	keep := make(map[string]bool,len(records))
	for _,rec := range records {
		if rel,ok := relativeTo(d.root,rec.BinaryPath); ok {
			keep[filepath.Join(d.root,rel)] = true
		}
	}
	var dirs []string
	err = filepath.WalkDir(d.root,func(path string,entry fs.DirEntry,err error) error {
		if err != nil { return err }
		if entry.IsDir() { dirs=append(dirs,path); return nil }
		if keep[path] { return nil }
		return os.Remove(path)
	})
	if err != nil { return err }
	for i:=len(dirs)-1;i>=0;i-- {
		entries,err:=os.ReadDir(dirs[i])
		if err != nil { return err }
		if len(entries)==0 {
			if err:=os.Remove(dirs[i]);err!=nil { return err }
		}
	}
	return nil
}

func relativeTo(root,path string) (string,bool) {
	rel,err := filepath.Rel(root,filepath.Clean(path))
	return rel,err==nil && rel!="." && rel!=".." && !strings.HasPrefix(rel,".."+string(os.PathSeparator)) && !filepath.IsAbs(rel)
}

// migrateLegacy performs the one-time on-disk layout upgrade under the schema
// lock. Publication precedes the database transaction; the old directory is
// removed only after the new references have committed. If interrupted, the
// existence of the old directory causes this upgrade to resume on next open.
func (d *DB) migrateLegacy(root string) error {
	fi,err := os.Lstat(root)
	if os.IsNotExist(err) { return nil }
	if err != nil { return err }
	if !fi.IsDir() { return fmt.Errorf("invalid legacy extension directory: %s",root) }
	records,err := d.List()
	if err != nil { return err }
	type relocation struct { command, old, next string }
	var moves []relocation
	for _,rec := range records {
		rel,ok := relativeTo(root,rec.BinaryPath)
		if !ok { continue }
		old := filepath.Join(root,rel)
		// Never traverse symbolic links while importing a legacy executable.
		resolved,err := filepath.EvalSymlinks(old)
		if os.IsNotExist(err) {
			// Preserve the failed assignment without manufacturing a binary or
			// selecting a builtin. It remains explicitly removable/reinstallable.
			missing := sha256.Sum256([]byte("missing:"+old))
			moves = append(moves,relocation{rec.Argv0,rec.BinaryPath,filepath.Join(d.root,"missing-"+hex.EncodeToString(missing[:]))})
			continue
		}
		if err != nil { return err }
		resolvedRoot,err := filepath.EvalSymlinks(root)
		if err != nil { return err }
		if filepath.Clean(resolved)!=filepath.Join(resolvedRoot,rel) {
			return fmt.Errorf("legacy executable traverses a symbolic link: %s",old)
		}
		info,err := os.Stat(resolved)
		if err != nil { return err }
		if !info.Mode().IsRegular() { return fmt.Errorf("invalid legacy executable: %s",old) }
		next,err := d.publish(resolved)
		if err != nil { return err }
		moves = append(moves,relocation{rec.Argv0,rec.BinaryPath,next})
	}
	tx,err := d.db.Begin()
	if err != nil { return err }
	defer tx.Rollback()
	for _,move := range moves {
		result,err := tx.Exec(`UPDATE plugins SET binary_path=? WHERE argv0=? AND binary_path=?`,move.next,move.command,move.old)
		if err != nil { return err }
		n,err := result.RowsAffected()
		if err != nil { return err }
		if n!=1 { return fmt.Errorf("legacy assignment changed: %s",move.command) }
	}
	if err := tx.Commit(); err != nil { return err }
	return os.RemoveAll(root)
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
func (d *DB) publish(binary string) (path string, err error) {
	sum, err := digest(binary)
	if err != nil { return "", err }
	root := d.root
	if err := d.ensureRoot(); err != nil { return "", err }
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
