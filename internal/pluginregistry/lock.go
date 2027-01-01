package pluginregistry

import (
	"fmt"
	"os"
	"path/filepath"

)

// lockNamed is private to registry sessions. Closing the file releases the OS lock.
func lockNamed(dir, name string, exclusive bool) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil { return nil, err }
	if err := lockFile(f, exclusive); err != nil {
		f.Close()
		return nil, fmt.Errorf("lock extensions: %w", err)
	}
	return f, nil
}
