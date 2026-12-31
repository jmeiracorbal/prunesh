// Package kubectl filters finite human-readable Kubernetes output.
package kubectl

import (
	"regexp"
	"strings"

	"github.com/prunesh/prunesh/internal/commandargs"
	"github.com/prunesh/prunesh/internal/outputfilter"
	"github.com/prunesh/prunesh/internal/registry"
)

func init() { registry.Register(&Module{}) }

type Module struct{}

func (*Module) Name() string { return "kubectl" }
func (*Module) Rewrite([]string) ([]string, bool) { return nil, false }
func (*Module) TokensBefore(output string) int { return registry.EstimateTokens(output) }
func (*Module) TokensAfter(output string) int { return registry.EstimateTokens(output) }

func subcommand(args []string) (string, []string) {
	return commandargs.Split(args,
		[]string{"--namespace", "-n", "--context", "--cluster", "--user", "--kubeconfig", "--server", "-s", "--request-timeout", "--as", "--as-group", "--token", "--certificate-authority", "--client-certificate", "--client-key", "--cache-dir"},
		[]string{"--insecure-skip-tls-verify", "--match-server-version", "--disable-compression"})
}

func (*Module) Captures(args []string) bool {
	sub, rest := subcommand(args)
	if commandargs.Has(rest, "-o", "--output", "--template", "--raw", "--help", "-h") {
		return false
	}
	switch sub {
	case "get":
		return !commandargs.Has(rest, "--watch", "--watch-only", "-w", "--no-headers")
	case "describe":
		return true
	case "logs":
		return !commandargs.Has(rest, "--follow", "-f", "--tail", "--since", "--since-time", "--limit-bytes")
	}
	return false
}

var padding = regexp.MustCompile(`[ \t]{2,}`)

func (m *Module) FilterOutput(args []string, output string, exitCode int) string {
	if exitCode != 0 || !m.Captures(args) {
		return output
	}
	sub, _ := subcommand(args)
	if sub == "logs" {
		return outputfilter.Tail(output, 100)
	}
	// Keep every resource, field, condition and event. Only alignment is reduced.
	lines := strings.Split(output, "\n")
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		if sub == "describe" {
			colon := strings.Index(trimmed, ":")
			if colon < 0 {
				continue
			}
			value := trimmed[colon+1:]
			if strings.HasPrefix(value, "  ") {
				lines[i] = line[:len(line)-len(trimmed)] + trimmed[:colon+1] + " " + strings.TrimLeft(value, " \t")
			}
		} else {
			lines[i] = line[:len(line)-len(trimmed)] + padding.ReplaceAllString(trimmed, " ")
		}
	}
	return strings.Join(lines, "\n")
}
