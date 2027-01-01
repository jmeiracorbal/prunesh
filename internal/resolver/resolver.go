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
	rec, err := activeRecord(name)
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

// Registered reports whether routing to the proxy is required. It does not
// instantiate, prepare or execute an extension. Even an incompatible active
// extension owns its command until explicitly removed or replaced.
func Registered(name string) (bool, error) {
	rec, err := activeRecord(name)
	if err != nil {
		return false, err
	}
	return rec != nil || registry.Get(name) != nil, nil
}

func activeRecord(name string) (*pluginregistry.Record, error) {
	db, err := pluginregistry.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return db.Active(name)
}
