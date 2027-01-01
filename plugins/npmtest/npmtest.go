// Package npmtest filters npm package commands and npm/pnpm/npx test output.
package npmtest

import (
	"context"
	"strings"

	"github.com/prunesh/prunesh/internal/commandargs"
	"github.com/prunesh/prunesh/internal/outputfilter"
	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/registry"
)

func init() {
	registry.Register(&npmModule{})
	registry.Register(&pnpmModule{})
	registry.Register(&npxModule{})
}

type npmModule struct{}

func (m *npmModule) Name() string { return "npm" }

func (*npmModule) captures(args []string) bool {
	if len(args) == 0 || commandargs.Has(args, "--json", "--parseable", "-p", "--watch", "--watchAll", "--interactive", "--help") {
		return false
	}
	if IsPackageTest(args) {
		return true
	}
	switch args[0] {
	case "install", "i", "ci", "add", "uninstall", "remove", "rm", "audit", "ls", "list", "outdated":
		return true
	}
	return false
}

func (m *npmModule) filterOutput(args []string, output string, exitCode int) string {
	if exitCode != 0 || !m.captures(args) || output == "" {
		return output
	}
	if IsPackageTest(args) {
		return Filter(output, exitCode)
	}
	switch args[0] {
	case "install", "i", "ci", "add", "uninstall", "remove", "rm":
		var kept []string
		for _, line := range strings.Split(strings.TrimSuffix(output, "\n"), "\n") {
			t := strings.TrimSpace(line)
			if strings.HasSuffix(t, "packages are looking for funding") ||
				strings.HasSuffix(t, "package is looking for funding") ||
				t == "run `npm fund` for details" {
				continue
			}
			kept = append(kept, line)
		}
		return strings.Join(kept, "\n") + "\n"
	case "ls", "list":
		return outputfilter.Head(output, 50)
	case "outdated":
		return outputfilter.Head(output, 30)
	case "audit":
		var kept []string
		for _, line := range strings.Split(strings.TrimSuffix(output, "\n"), "\n") {
			if strings.TrimSpace(line) != "" {
				kept = append(kept, line)
			}
		}
		return strings.Join(kept, "\n") + "\n"
	}
	return output
}

type pnpmModule struct{}

func (m *pnpmModule) Name() string { return "pnpm" }

func (*pnpmModule) captures(args []string) bool {
	return IsPackageTest(args) && !commandargs.Has(args, "--watch", "--watchAll", "--json", "--interactive")
}

func (m *pnpmModule) filterOutput(args []string, output string, exitCode int) string {
	if !m.captures(args) || exitCode != 0 {
		return output
	}
	return Filter(output, exitCode)
}

type npxModule struct{}

func (m *npxModule) Name() string { return "npx" }

func (*npxModule) captures(args []string) bool {
	return IsNpxTest(args) && !commandargs.Has(args, "--watch", "--watchAll", "--json", "--interactive")
}

func (m *npxModule) filterOutput(args []string, output string, exitCode int) string {
	if !m.captures(args) || exitCode != 0 {
		return output
	}
	return Filter(output, exitCode)
}


func (m *npmModule) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	if !m.captures(args) {
		return contract.ExecutionPlan{Mode: contract.Inherit, Args: args}, nil
	}
	return contract.ExecutionPlan{Mode: contract.Capture, Args: args}, nil
}

func (m *npmModule) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	return contract.FilterResult{Output: m.filterOutput(req.Args, req.Output, req.ExitCode)}, nil
}

func (m *pnpmModule) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	if !m.captures(args) {
		return contract.ExecutionPlan{Mode: contract.Inherit, Args: args}, nil
	}
	return contract.ExecutionPlan{Mode: contract.Capture, Args: args}, nil
}

func (m *pnpmModule) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	return contract.FilterResult{Output: m.filterOutput(req.Args, req.Output, req.ExitCode)}, nil
}

func (m *npxModule) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	if !m.captures(args) {
		return contract.ExecutionPlan{Mode: contract.Inherit, Args: args}, nil
	}
	return contract.ExecutionPlan{Mode: contract.Capture, Args: args}, nil
}

func (m *npxModule) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	return contract.FilterResult{Output: m.filterOutput(req.Args, req.Output, req.ExitCode)}, nil
}
