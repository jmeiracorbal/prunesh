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

func (m *Module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	output := req.Output
	return contract.FilterResult{Output: matchgroup.Format(output)}, nil
}

func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	return contract.ExecutionPlan{Mode: contract.Capture, Args: args}, nil
}

