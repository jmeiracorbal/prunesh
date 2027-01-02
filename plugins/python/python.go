// Package python handles supported python -m invocations.
package python

import (
	"context"
	"github.com/prunesh/prunesh/internal/pipfilter"
	"github.com/prunesh/prunesh/internal/pytestfilter"
	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/registry"
)

func init() {
	registry.Register(&Module{name: "python"})
	registry.Register(&Module{name: "python3"})
}

type Module struct{ name string }

func (m *Module) Name() string { return m.name }

// Only interpreter options before -m are recognized, not script arguments.
func invocation(args []string) (string, int) {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-m":
			if i+1 < len(args) {
				return args[i+1], i+2
			}
			return "", 0
		case "-B", "-E", "-I", "-O", "-OO", "-s", "-S", "-u", "-v", "-q", "-P":
			continue
		case "-W", "-X":
			i++
		default:
			return "", 0
		}
	}
	return "", 0
}

func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	plan := contract.ExecutionPlan{Mode: contract.Inherit, Args: args}
	name, start := invocation(args)
	switch name {
	case "pip":
		inner := pipfilter.Prepare(args[start:])
		if inner.Mode == contract.Capture {
			plan.Mode = inner.Mode
			plan.Args = append(args[:start:start], inner.Args...)
		}
	case "pytest":
		if pytestfilter.Captures(args[start:]) {
			plan.Mode = contract.Capture
		}
	}
	return plan, nil
}

func (m *Module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	args := req.Args
	output := req.Output
	exitCode := req.ExitCode
	name, start := invocation(args)
	switch name {
	case "pip":
		return contract.FilterResult{Output: pipfilter.FilterOutput(args[start:], output, exitCode)}, nil
	case "pytest":
		if pytestfilter.Captures(args[start:]) {
			return contract.FilterResult{Output: pytestfilter.Filter(output, exitCode)}, nil
		}
	}
	return contract.FilterResult{Output: output}, nil
}

