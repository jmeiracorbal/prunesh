// Package resolver selects a single implementation for a command.
package resolver

import (
	"fmt"
	"os"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/pluginregistry"
	"github.com/prunesh/prunesh/internal/pluginsubprocess"
	"github.com/prunesh/prunesh/internal/registry"
)

// Resolve holds a shared store lock for the lifetime of an external invocation.
// The caller closes the lease after preparation, target execution and filtering.
func Resolve(name string) (contract.Module, *os.File, error) {
	lease, err := pluginregistry.Lock(false)
	if err != nil { return nil, nil, err }
	rec, err := activeRecord(name)
	if err != nil {
		lease.Close()
		return nil, nil, err
	}
	if rec == nil {
		lease.Close()
		return registry.Get(name), nil, nil
	}
	if rec.Contract != contract.Protocol {
		lease.Close()
		return nil, nil, fmt.Errorf("extension for %q uses unsupported contract %q; reinstall with %s", name, rec.Contract, contract.Protocol)
	}
	return pluginsubprocess.NewModule(name, rec.BinaryPath), lease, nil
}

// Registered only checks ownership; it does not invoke an extension.
func Registered(name string) (bool, error) {
	lease, err := pluginregistry.Lock(false)
	if err != nil { return false, err }
	defer lease.Close()
	rec, err := activeRecord(name)
	if err != nil { return false, err }
	return rec != nil || registry.Get(name) != nil, nil
}

func activeRecord(name string) (*pluginregistry.Record, error) {
	db, err := pluginregistry.Open()
	if err != nil { return nil, err }
	defer db.Close()
	return db.Active(name)
}
