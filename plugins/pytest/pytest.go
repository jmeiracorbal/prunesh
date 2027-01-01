// Package pytest filters pytest command output for Claude Code.
package pytest

import (
	"context"
	"github.com/prunesh/prunesh/internal/pytestfilter"
	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/registry"
)

func init() {
	registry.Register(&Module{})
}

type Module struct{}

func (m *Module) Name() string { return "pytest" }

func (m *Module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	output := req.Output
	exitCode := req.ExitCode
	return contract.FilterResult{Output: pytestfilter.Filter(output, exitCode)}, nil
}

func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	plan := contract.ExecutionPlan{Mode: contract.Inherit, Args: args}
	if pytestfilter.Captures(args) { plan.Mode=contract.Capture }
	return plan,nil
}

