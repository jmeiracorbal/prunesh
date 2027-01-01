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

func (m *Module) rewrite(args []string) ([]string, bool) {
	if hasArg(args, "--help") {
		return nil, false
	}
	if hasShortOrLong(args, 'c', "--count") || hasShortOrLong(args, 'l', "--files-with-matches") ||
		hasArg(args, "-L") || hasArg(args, "--files-without-match") ||
		hasShortOrLong(args, 'o', "--only-matching") {
		return nil, false
	}

	var extra []string
	if !hasShortOrLong(args, 'n', "--line-number") {
		extra = append(extra, "-n")
	}
	if !hasShortOrLong(args, 'H', "--with-filename") {
		extra = append(extra, "-H")
	}
	if len(extra) == 0 {
		return nil, false
	}
	return append(extra, args...), true
}

func (m *Module) filterOutput(_ []string, output string, _ int) string {
	return matchgroup.Format(output)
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

func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	if rewritten, changed := m.rewrite(args); changed {
		args = rewritten
	}
	return contract.ExecutionPlan{Mode: contract.Capture, Args: args}, nil
}

func (m *Module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	return contract.FilterResult{Output: m.filterOutput(req.Args, req.Output, req.ExitCode)}, nil
}
