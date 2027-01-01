package plugininstall

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/prunesh/prunesh/internal/pluginregistry"
	"github.com/prunesh/prunesh/internal/storage"
)

// collect removes unreferenced artifacts from Prunesh-owned directories only.
// It is called under the exclusive lock, so it cannot remove an executable
// being used by the proxy or another installer. It also recovers incomplete
// publication after an interrupted install.
func collect(db *pluginregistry.DB) error {
	records, err := db.List()
	if err != nil { return err }
	keep := make(map[string]bool, len(records))
	for _, record := range records {
		keep[filepath.Clean(record.BinaryPath)] = true
	}
	base, err := storage.Dir()
	if err != nil { return err }
	for _, name := range []string{"extensions", "plugins"} {
		root := filepath.Join(base, name)
		info, err := os.Lstat(root)
		if os.IsNotExist(err) { continue }
		if err != nil { return err }
		if !info.IsDir() { return fmt.Errorf("invalid extension directory %s", root) }
		var dirs []string
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil { return err }
			if d.IsDir() { dirs = append(dirs, path); return nil }
			if keep[filepath.Clean(path)] { return nil }
			return os.Remove(path)
		})
		if err != nil { return err }
		for i := len(dirs)-1; i >= 0; i-- {
			entries, err := os.ReadDir(dirs[i])
			if err != nil { return err }
			if len(entries) == 0 {
				if err := os.Remove(dirs[i]); err != nil { return err }
			}
		}
	}
	return nil
}

// List reconciles unreferenced artifacts before reporting active assignments.
// Recovery needs no extra CLI operation.
func List() ([]pluginregistry.Record, error) {
	lease, err := pluginregistry.Lock(true)
	if err != nil { return nil, err }
	defer lease.Close()
	db, err := pluginregistry.Open()
	if err != nil { return nil, err }
	defer db.Close()
	if err := collect(db); err != nil { return nil, err }
	return db.List()
}
