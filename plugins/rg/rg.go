// Module rg: filters `rg` (ripgrep) output for Claude Code.
package rg

import (
	"context"
	"github.com/prunesh/prunesh/internal/matchgroup"
	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/registry"
)

func init() {
	registry.Register(&Module{})
}

type Module struct{}

func (m *Module) Name() string { return "rg" }

func (m *Module) filterOutput(_ []string, output string, _ int) string {
	return matchgroup.Format(output)
}


func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	return contract.ExecutionPlan{Mode: contract.Capture, Args: args}, nil
}

func (m *Module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	return contract.FilterResult{Output: m.filterOutput(req.Args, req.Output, req.ExitCode)}, nil
}
