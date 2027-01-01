// Package kubectl filters finite human-readable Kubernetes output.
package kubectl

import (
	"context"
	"regexp"
	"strings"

	"github.com/prunesh/prunesh/internal/commandargs"
	"github.com/prunesh/prunesh/internal/outputfilter"
	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/registry"
)

func init() { registry.Register(&Module{}) }

type Module struct{}

func (*Module) Name() string { return "kubectl" }
func subcommand(args []string) (string, []string) {
	return commandargs.Split(args,
		[]string{"--namespace", "-n", "--context", "--cluster", "--user", "--kubeconfig", "--server", "-s", "--request-timeout", "--as", "--as-group", "--token", "--certificate-authority", "--client-certificate", "--client-key", "--cache-dir"},
		[]string{"--insecure-skip-tls-verify", "--match-server-version", "--disable-compression"})
}

func (*Module) captures(args []string) bool {
	sub, rest := subcommand(args)
	if commandargs.Has(rest, "-o", "--output", "--template", "--raw", "--help", "-h", "--show-labels", "--sort-by", "--chunk-size", "--v", "-v") {
		return false
	}
	switch sub {
	case "get":
		return !commandargs.Has(rest, "--watch", "--watch-only", "-w", "--no-headers")
	case "describe":
		return true
	case "logs":
		return !commandargs.Has(rest, "--follow", "-f", "--tail", "--since", "--since-time", "--limit-bytes", "--timestamps", "--prefix", "--previous", "-p", "--all-containers", "--all-pods")
	}
	return false
}

var padding = regexp.MustCompile(`[ \t]{2,}`)

func (m *Module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	args := req.Args
	output := req.Output
	exitCode := req.ExitCode
	if exitCode != 0 || !m.captures(args) {
		return contract.FilterResult{Output: output}, nil
	}
	sub, _ := subcommand(args)
	if sub == "logs" {
		return contract.FilterResult{Output: outputfilter.Tail(output, 100)}, nil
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
	return contract.FilterResult{Output: strings.Join(lines, "\n")}, nil
}

func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	if !m.captures(args) {
		return contract.ExecutionPlan{Mode: contract.Inherit, Args: args}, nil
	}
	return contract.ExecutionPlan{Mode: contract.Capture, Args: args}, nil
}

