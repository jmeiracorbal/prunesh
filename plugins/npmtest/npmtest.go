// Package npmtest filters npm package commands and npm/pnpm/npx test output.
package npmtest

import (
	"strings"

	"github.com/prunesh/prunesh/internal/commandargs"
	"github.com/prunesh/prunesh/internal/outputfilter"
	"github.com/prunesh/prunesh/internal/registry"
)

func init() {
	registry.Register(&npmModule{})
	registry.Register(&pnpmModule{})
	registry.Register(&npxModule{})
}

type npmModule struct{}

func (m *npmModule) Name() string { return "npm" }

func (m *npmModule) Rewrite(args []string) ([]string, bool) {
	return nil, false
}

func (*npmModule) Captures(args []string) bool {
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

func (m *npmModule) FilterOutput(args []string, output string, exitCode int) string {
	if exitCode != 0 || !m.Captures(args) || output == "" {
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

func (m *npmModule) TokensBefore(output string) int { return registry.EstimateTokens(output) }
func (m *npmModule) TokensAfter(filtered string) int {
	return registry.EstimateTokens(filtered)
}

type pnpmModule struct{}

func (m *pnpmModule) Name() string { return "pnpm" }

func (m *pnpmModule) Rewrite(args []string) ([]string, bool) {
	return nil, false
}

func (*pnpmModule) Captures(args []string) bool {
	return IsPackageTest(args) && !commandargs.Has(args, "--watch", "--watchAll", "--json", "--interactive")
}

func (m *pnpmModule) FilterOutput(args []string, output string, exitCode int) string {
	if !m.Captures(args) || exitCode != 0 {
		return output
	}
	return Filter(output, exitCode)
}

func (m *pnpmModule) TokensBefore(output string) int { return registry.EstimateTokens(output) }
func (m *pnpmModule) TokensAfter(filtered string) int {
	return registry.EstimateTokens(filtered)
}

type npxModule struct{}

func (m *npxModule) Name() string { return "npx" }

func (m *npxModule) Rewrite(args []string) ([]string, bool) {
	return nil, false
}

func (*npxModule) Captures(args []string) bool {
	return IsNpxTest(args) && !commandargs.Has(args, "--watch", "--watchAll", "--json", "--interactive")
}

func (m *npxModule) FilterOutput(args []string, output string, exitCode int) string {
	if !m.Captures(args) || exitCode != 0 {
		return output
	}
	return Filter(output, exitCode)
}

func (m *npxModule) TokensBefore(output string) int { return registry.EstimateTokens(output) }
func (m *npxModule) TokensAfter(filtered string) int {
	return registry.EstimateTokens(filtered)
}
