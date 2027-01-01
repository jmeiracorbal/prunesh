package pluginregistry

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/prunesh/prunesh/internal/storage"
)

// Lock protects artifact publication and removal against external invocations.
// The returned file owns the OS lock until closed, including on process exit.
func Lock(exclusive bool) (*os.File, error) {
	dir, err := storage.Dir()
	if err != nil { return nil, err }
	return lockNamed(dir, "plugins.lock", exclusive)
}

func lockNamed(dir, name string, exclusive bool) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil { return nil, err }
	if err := lockFile(f, exclusive); err != nil {
		f.Close()
		return nil, fmt.Errorf("lock extensions: %w", err)
	}
	return f, nil
}
