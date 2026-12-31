// Package pip registers the shared pip filter for native pip executables.
package pip

import (
	"github.com/prunesh/prunesh/internal/pipfilter"
	"github.com/prunesh/prunesh/internal/registry"
)

func init() {
	registry.Register(&Module{name: "pip"})
	registry.Register(&Module{name: "pip3"})
}

type Module struct{ name string }

func (m *Module) Name() string { return m.name }
func (*Module) Captures(args []string) bool { return pipfilter.Captures(args) }
func (*Module) Rewrite(args []string) ([]string, bool) { return pipfilter.Rewrite(args) }
func (*Module) FilterOutput(args []string, output string, exitCode int) string {
	return pipfilter.FilterOutput(args, output, exitCode)
}
func (*Module) TokensBefore(output string) int { return registry.EstimateTokens(output) }
func (*Module) TokensAfter(output string) int { return registry.EstimateTokens(output) }
