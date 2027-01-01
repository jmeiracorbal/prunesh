// Package gh filters finite human-readable GitHub CLI output.
package gh

import (
	"context"
	"strings"

	"github.com/prunesh/prunesh/internal/commandargs"
	"github.com/prunesh/prunesh/internal/outputfilter"
	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/registry"
)

func init() { registry.Register(&Module{}) }

type Module struct{}

func (*Module) Name() string { return "gh" }
func commands(args []string) (string, string, []string) {
	group, rest := commandargs.Split(args, []string{"-R", "--repo"}, nil)
	sub, rest := commandargs.Split(rest, nil, nil)
	return group, sub, rest
}

func (*Module) captures(args []string) bool {
	group, sub, rest := commands(args)
	if commandargs.Has(rest, "--json", "--jq", "-q", "--template", "-t", "--web", "-w", "--watch", "--log", "--log-failed", "--comments", "--help") {
		return false
	}
	switch group {
	case "pr":
		return sub == "list" || sub == "view" || sub == "checks"
	case "issue", "run":
		return sub == "list" || sub == "view"
	case "release", "workflow":
		return sub == "list"
	}
	return false
}

func (m *Module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	args := req.Args
	output := req.Output
	exitCode := req.ExitCode
	if exitCode != 0 || !m.captures(args) {
		return contract.FilterResult{Output: output}, nil
	}
	group, sub, rest := commands(args)
	if sub == "list" {
		if commandargs.Has(rest, "--limit", "-L") {
			return contract.FilterResult{Output: output}, nil
		}
		return contract.FilterResult{Output: outputfilter.Head(output, 20)}, nil
	}
	if group == "pr" && sub == "checks" {
		lines := strings.Split(output, "\n")
		for i, line := range lines {
			cols := strings.Split(line, "\t")
			if len(cols) < 3 {
				continue
			}
			status := strings.ToLower(strings.TrimSpace(cols[1]))
			if status != "pass" && status != "success" {
				continue
			}
			last := strings.TrimSpace(cols[len(cols)-1])
			if strings.HasPrefix(last, "https://") || strings.HasPrefix(last, "http://") {
				lines[i] = strings.Join(cols[:len(cols)-1], "\t")
			}
		}
		return contract.FilterResult{Output: strings.Join(lines, "\n")}, nil
	}
	lines := strings.Split(strings.TrimSuffix(output, "\n"), "\n")
	if len(lines) > 0 && strings.HasPrefix(strings.TrimSpace(lines[len(lines)-1]), "View this ") && strings.Contains(lines[len(lines)-1], "on GitHub") {
		return contract.FilterResult{Output: strings.Join(lines[:len(lines)-1], "\n") + "\n"}, nil
	}
	return contract.FilterResult{Output: output}, nil
}

func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	if !m.captures(args) {
		return contract.ExecutionPlan{Mode: contract.Inherit, Args: args}, nil
	}
	return contract.ExecutionPlan{Mode: contract.Capture, Args: args}, nil
}

