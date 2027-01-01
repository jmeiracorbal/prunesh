// Package pip registers the shared pip filter for native pip executables.
package pip

import (
	"context"
	"github.com/prunesh/prunesh/internal/pipfilter"
	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/registry"
)

func init() {
	registry.Register(&Module{name: "pip"})
	registry.Register(&Module{name: "pip3"})
}

type Module struct{ name string }

func (m *Module) Name() string { return m.name }
func (*Module) captures(args []string) bool { return pipfilter.Captures(args) }
func (*Module) rewrite(args []string) ([]string, bool) { return pipfilter.Rewrite(args) }
func (*Module) filterOutput(args []string, output string, exitCode int) string {
	return pipfilter.FilterOutput(args, output, exitCode)
}

func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	if !m.captures(args) {
		return contract.ExecutionPlan{Mode: contract.Inherit, Args: args}, nil
	}
	if rewritten, changed := m.rewrite(args); changed {
		args = rewritten
	}
	return contract.ExecutionPlan{Mode: contract.Capture, Args: args}, nil
}

func (m *Module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	return contract.FilterResult{Output: m.filterOutput(req.Args, req.Output, req.ExitCode)}, nil
}
