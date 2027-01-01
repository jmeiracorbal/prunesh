package plugininstall

import (
	"fmt"
	"github.com/prunesh/prunesh/internal/pluginregistry"
)

// Uninstall removes the external assignment for the named command. Repeating
// the operation is safe; no previously installed extension is promoted.
func Uninstall(command string) error {
	if command == "" { return fmt.Errorf("command is required") }
	lease, err := pluginregistry.Lock(true)
	if err != nil { return err }
	defer lease.Close()
	db, err := pluginregistry.Open()
	if err != nil { return err }
	defer db.Close()
	if err := db.Uninstall(command); err != nil { return err }
	if err := collect(db); err != nil { return fmt.Errorf("extension unassigned but cleanup failed: %w", err) }
	return nil
}
