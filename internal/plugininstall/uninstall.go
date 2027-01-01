package plugininstall

import (
	"errors"
	"fmt"
	"github.com/prunesh/prunesh/internal/pluginregistry"
)

// Uninstall removes an assignment without promoting another extension.
func Uninstall(command string) (err error) {
	if command=="" { return fmt.Errorf("command is required") }
	db,err := pluginregistry.OpenWrite()
	if err != nil { return err }
	defer func() { err = errors.Join(err,db.Close()) }()
	if err := db.Uninstall(command); err != nil { return err }
	if err := db.Collect(); err != nil { return fmt.Errorf("extension unassigned but cleanup failed: %w",err) }
	return nil
}
