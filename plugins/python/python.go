// Package python handles supported python -m invocations.
package python

import (
	"github.com/prunesh/prunesh/internal/commandargs"
	"github.com/prunesh/prunesh/internal/pipfilter"
	"github.com/prunesh/prunesh/internal/pytestfilter"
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

func (*Module) Captures(args []string) bool {
	name, start := invocation(args)
	switch name {
	case "pip":
		return pipfilter.Captures(args[start:])
	case "pytest":
		return !commandargs.Has(args[start:], "--pdb", "--trace", "--capture=no", "-s")
	}
	return false
}

func (*Module) Rewrite(args []string) ([]string, bool) {
	name, start := invocation(args)
	if name != "pip" {
		return nil, false
	}
	rewritten, changed := pipfilter.Rewrite(args[start:])
	if !changed {
		return nil, false
	}
	return append(append([]string(nil), args[:start]...), rewritten...), true
}

func (m *Module) FilterOutput(args []string, output string, exitCode int) string {
	if !m.Captures(args) {
		return output
	}
	name, start := invocation(args)
	switch name {
	case "pip":
		return pipfilter.FilterOutput(args[start:], output, exitCode)
	case "pytest":
		return pytestfilter.Filter(output, exitCode)
	}
	return output
}

func (*Module) TokensBefore(output string) int { return registry.EstimateTokens(output) }
func (*Module) TokensAfter(output string) int { return registry.EstimateTokens(output) }

func IsPytestInvocation(args []string) bool {
	name, _ := invocation(args)
	return name == "pytest"
}
