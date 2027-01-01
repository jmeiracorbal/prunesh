// Package resolver selects a single implementation for a command.
package resolver

import (
	"fmt"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/pluginregistry"
	"github.com/prunesh/prunesh/internal/pluginsubprocess"
	"github.com/prunesh/prunesh/internal/registry"
)

// Resolve is shared by the hooks and proxy. A registered external implementation
// owns the command; an incompatible registration is an error, not a builtin fallback.
func Resolve(name string) (contract.Module, error) {
	db, err := pluginregistry.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rec, err := db.Active(name)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return registry.Get(name), nil
	}
	if rec.Contract != contract.Protocol {
		return nil, fmt.Errorf("extension %q uses unsupported contract %q; reinstall with %s", rec.ID, rec.Contract, contract.Protocol)
	}
	return pluginsubprocess.NewModule(name, rec.BinaryPath), nil
}
