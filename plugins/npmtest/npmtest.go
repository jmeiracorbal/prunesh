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
	if len(args) == 0 || commandargs.Has(args, "--json", "--parseable", "-p", "--watch", "--watchAll", "--interactive", "--help", "--reporter", "--reporters", "--version", "--ui", "--runInBand", "--long", "-l", "--depth") {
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

func (m *npmModule) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	args := req.Args
	output := req.Output
	exitCode := req.ExitCode
	if exitCode != 0 || !m.captures(args) || output == "" {
		return contract.FilterResult{Output: output}, nil
	}
	if IsPackageTest(args) {
		return contract.FilterResult{Output: Filter(output, exitCode)}, nil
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
		return contract.FilterResult{Output: strings.Join(kept, "\n") + "\n"}, nil
	case "ls", "list":
		return contract.FilterResult{Output: outputfilter.Head(output, 50)}, nil
	case "outdated":
		return contract.FilterResult{Output: outputfilter.Head(output, 30)}, nil
	case "audit":
		var kept []string
		for _, line := range strings.Split(strings.TrimSuffix(output, "\n"), "\n") {
			if strings.TrimSpace(line) != "" {
				kept = append(kept, line)
			}
		}
		return contract.FilterResult{Output: strings.Join(kept, "\n") + "\n"}, nil
	}
	return contract.FilterResult{Output: output}, nil
}

type pnpmModule struct{}

func (m *pnpmModule) Name() string { return "pnpm" }

func (*pnpmModule) captures(args []string) bool {
	return IsPackageTest(args) && !commandargs.Has(args, "--watch", "--watchAll", "--json", "--interactive", "--reporter", "--reporters", "--help", "--version", "--ui", "--runInBand")
}

func (m *pnpmModule) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	args := req.Args
	output := req.Output
	exitCode := req.ExitCode
	if !m.captures(args) || exitCode != 0 {
		return contract.FilterResult{Output: output}, nil
	}
	return contract.FilterResult{Output: Filter(output, exitCode)}, nil
}

type npxModule struct{}

func (m *npxModule) Name() string { return "npx" }

func (*npxModule) captures(args []string) bool {
	return IsNpxTest(args) && !commandargs.Has(args, "--watch", "--watchAll", "--json", "--interactive", "--reporter", "--reporters", "--help", "--version", "--ui", "--runInBand")
}

func (m *npxModule) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	args := req.Args
	output := req.Output
	exitCode := req.ExitCode
	if !m.captures(args) || exitCode != 0 {
		return contract.FilterResult{Output: output}, nil
	}
	return contract.FilterResult{Output: Filter(output, exitCode)}, nil
}

func (m *npmModule) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	if !m.captures(args) {
		return contract.ExecutionPlan{Mode: contract.Inherit, Args: args}, nil
	}
	return contract.ExecutionPlan{Mode: contract.Capture, Args: args}, nil
}

func (m *pnpmModule) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	if !m.captures(args) {
		return contract.ExecutionPlan{Mode: contract.Inherit, Args: args}, nil
	}
	return contract.ExecutionPlan{Mode: contract.Capture, Args: args}, nil
}

func (m *npxModule) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	if !m.captures(args) {
		return contract.ExecutionPlan{Mode: contract.Inherit, Args: args}, nil
	}
	return contract.ExecutionPlan{Mode: contract.Capture, Args: args}, nil
}

