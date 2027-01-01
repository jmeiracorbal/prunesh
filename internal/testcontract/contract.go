// Package testcontract exercises modules through the public extension contract.
package testcontract

import (
	"context"
	"slices"
	"testing"

	"github.com/prunesh/prunesh/contract"
)

// Plan validates the same plan the proxy consumes.
func Plan(t *testing.T, m contract.Module, args []string) contract.ExecutionPlan {
	t.Helper()
	req := contract.PrepareRequest{Args: args}
	plan, err := m.Prepare(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if err := contract.ValidatePlan(req, plan); err != nil {
		t.Fatal(err)
	}
	return plan
}

// ChangedArgs compares the effective arguments with the original input.
func ChangedArgs(t *testing.T, m contract.Module, args []string) ([]string, bool) {
	t.Helper()
	plan := Plan(t, m, args)
	return plan.Args, !slices.Equal(args, plan.Args)
}

func Captures(t *testing.T, m contract.Module, args []string) bool {
	t.Helper()
	return Plan(t, m, args).Mode == contract.Capture
}

// Output tests the filter with an explicit execution result.
func Output(t *testing.T, m contract.Module, args []string, output string, exitCode int) string {
	t.Helper()
	result, err := m.Filter(context.Background(), contract.FilterRequest{Args: args, Output: output, ExitCode: exitCode})
	if err != nil {
		t.Fatal(err)
	}
	return result.Output
}
