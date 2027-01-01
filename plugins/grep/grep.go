// Module grep: filters `grep` output for Claude Code.
package grep

import (
	"context"
	"strings"

	"github.com/prunesh/prunesh/internal/matchgroup"
	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/registry"
)

func init() {
	registry.Register(&Module{})
}

type Module struct{}

func (m *Module) Name() string { return "grep" }

func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	plan := contract.ExecutionPlan{Mode: contract.Capture, Args: args}
	if hasArg(args, "--help") {
		return plan, nil
	}
	if hasShortOrLong(args, 'c', "--count") || hasShortOrLong(args, 'l', "--files-with-matches") ||
		hasArg(args, "-L") || hasArg(args, "--files-without-match") ||
		hasShortOrLong(args, 'o', "--only-matching") {
		return plan, nil
	}

	var extra []string
	if !hasShortOrLong(args, 'n', "--line-number") {
		extra = append(extra, "-n")
	}
	if !hasShortOrLong(args, 'H', "--with-filename") {
		extra = append(extra, "-H")
	}
	if len(extra) == 0 {
		return plan, nil
	}
	plan.Args = append(extra, args...)
	return plan, nil
}

func (m *Module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	output := req.Output
	return contract.FilterResult{Output: matchgroup.Format(output)}, nil
}

func hasArg(args []string, want string) bool {
	for _, a := range args {
		if a == want {
			return true
		}
	}
	return false
}

func hasShortOrLong(args []string, short byte, long string) bool {
	for _, a := range args {
		if a == long || strings.HasPrefix(a, long+"=") {
			return true
		}
		if len(a) >= 2 && a[0] == '-' && a[1] != '-' {
			if strings.IndexByte(a, short) >= 0 {
				return true
			}
		}
	}
	return false
}

