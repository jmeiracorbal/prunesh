// Package pip registers the shared pip filter for native pip executables.
package pip

import (
	"context"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/pipfilter"
	"github.com/prunesh/prunesh/internal/registry"
)

func init() {
	registry.Register(&Module{name: "pip"})
	registry.Register(&Module{name: "pip3"})
}

type Module struct{ name string }

func (m *Module) Name() string { return m.name }
func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	return pipfilter.Prepare(req.Args), nil
}

func (m *Module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	args := req.Args
	output := req.Output
	exitCode := req.ExitCode
	return contract.FilterResult{Output: pipfilter.FilterOutput(args, output, exitCode)}, nil
}

