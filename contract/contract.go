// Package contract defines the public, versioned Prunesh extension contract.
// Modules plan and filter; only the core executes the target command.
package contract

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Protocol identifies the wire representation of this contract.
const Protocol = "stdin/v2"

type Mode string

const (
	// Capture buffers stdout and stderr and filters the completed output.
	Capture Mode = "capture"
	// Inherit executes the original arguments with inherited streams.
	Inherit Mode = "inherit"
)

// PrepareRequest contains the original target command arguments.
type PrepareRequest struct {
	Args []string `json:"args"`
}

// ExecutionPlan explicitly selects execution mode, final arguments and environment.
// Environment entries have the form NAME=value and apply to the child only.
type ExecutionPlan struct {
	Mode Mode `json:"mode"`
	Args []string `json:"args"`
	Env  []string `json:"env"`
}

// FilterRequest carries the arguments and output from the actual execution.
// ExitCode is the exit status reported by the target process (or -1 when terminated by a signal).
type FilterRequest struct {
	Args []string `json:"args"`
	Output string `json:"output"`
	ExitCode int `json:"exit_code"`
}

type FilterResult struct {
	Output string `json:"output"`
}

// Module is implemented by builtins and user extensions alike.
// Prepare and Filter must be deterministic and must never execute commands,
// mutate application state, or synthesize output unrelated to the input.
type Module interface {
	Name() string
	Prepare(context.Context, PrepareRequest) (ExecutionPlan, error)
	Filter(context.Context, FilterRequest) (FilterResult, error)
}

// ValidatePlan rejects an incomplete plan or an attempt to alter an inherited invocation.
func ValidatePlan(req PrepareRequest, plan ExecutionPlan) error {
	switch plan.Mode {
	case Capture:
	case Inherit:
		if !slices.Equal(req.Args, plan.Args) || len(plan.Env) != 0 {
			return fmt.Errorf("inherit mode cannot modify arguments or environment")
		}
	default:
		return fmt.Errorf("invalid execution mode %q", plan.Mode)
	}
	for _, arg := range plan.Args {
		if strings.ContainsRune(arg, 0) {
			return fmt.Errorf("argument contains NUL")
		}
	}
	seen := make(map[string]bool)
	for _, entry := range plan.Env {
		key, _, ok := strings.Cut(entry, "=")
		if !ok || key == "" || strings.ContainsRune(entry, 0) || seen[key] {
			return fmt.Errorf("invalid or duplicate environment entry")
		}
		seen[key] = true
	}
	return nil
}
