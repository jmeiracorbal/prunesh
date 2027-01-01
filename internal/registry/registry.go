// Package registry provides the central module registry.
// Each module registers itself via Register() at init time.
// The core binary never imports modules directly — modules import registry.
package registry

import (
	"fmt"
	"strings"

	"github.com/prunesh/prunesh/contract"
)

var modules = map[string]contract.Module{}

// Register adds a module to the registry. Called from module init().
func Register(m contract.Module) {
	name := strings.ToLower(m.Name())
	if _, exists := modules[name]; exists {
		panic(fmt.Sprintf("prunesh: module %q already registered", name))
	}
	modules[name] = m
}

// Get returns the module for a given command name, or nil if not registered.
func Get(name string) contract.Module {
	return modules[strings.ToLower(name)]
}

// All returns all registered modules.
func All() map[string]contract.Module {
	result := make(map[string]contract.Module, len(modules))
	for k, v := range modules {
		result[k] = v
	}
	return result
}

// EstimateTokens estimates token count from byte length (~4 chars/token).
func EstimateTokens(s string) int {
	n := len(s) / 4
	if n == 0 && len(s) > 0 {
		return 1
	}
	return n
}

// NeverWorse selects between two representations of the same captured output.
// It never requires another command execution.
func NeverWorse(raw, filtered string) string {
	if EstimateTokens(filtered) > EstimateTokens(raw) {
		return raw
	}
	return filtered
}
