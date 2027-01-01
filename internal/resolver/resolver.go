// Package resolver selects a single implementation for a command.
package resolver

import (
	"fmt"
	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/pluginregistry"
	"github.com/prunesh/prunesh/internal/pluginsubprocess"
	"github.com/prunesh/prunesh/internal/registry"
)

// Resolve keeps a read session for the complete external invocation. A builtin
// is selected only when no external assignment exists.
func Resolve(name string) (contract.Module,*pluginregistry.DB,error) {
	db,err := pluginregistry.Open()
	if err != nil { return nil,nil,err }
	rec,err := db.Active(name)
	if err != nil { db.Close(); return nil,nil,err }
	if rec==nil { db.Close(); return registry.Get(name),nil,nil }
	if rec.Contract!=contract.Protocol {
		db.Close()
		return nil,nil,fmt.Errorf("extension for %q uses unsupported contract %q; reinstall with %s",name,rec.Contract,contract.Protocol)
	}
	return pluginsubprocess.NewModule(name,rec.BinaryPath),db,nil
}

// Registered checks ownership without invoking the extension.
func Registered(name string) (bool,error) {
	db,err := pluginregistry.Open()
	if err != nil { return false,err }
	defer db.Close()
	rec,err := db.Active(name)
	if err != nil { return false,err }
	return rec!=nil || registry.Get(name)!=nil,nil
}
