// Package tree filters `tree` output for Claude Code.
package tree

import (
	"github.com/prunesh/prunesh/internal/commandargs"
	"context"
	"fmt"
	"strings"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/registry"
)

const (
	minCompact = 12
	maxLines   = 40
)

func init() {
	registry.Register(&Module{})
}

type Module struct{}

func (m *Module) Name() string { return "tree" }

func (m *Module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	output := req.Output
	if req.ExitCode != 0 { return contract.FilterResult{Output:output},nil }
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	var entries []string
	for _, l := range lines {
		l = strings.TrimRight(l, "\r")
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		entries = append(entries, l)
	}
	if len(entries) < minCompact {
		return contract.FilterResult{Output: output}, nil
	}

	dirs, files := 0, 0
	for _, e := range entries {
		trimmed := strings.TrimSpace(e)
		if strings.HasSuffix(trimmed, "/") {
			dirs++
		} else {
			files++
		}
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("tree: %d entries (%d dirs, %d files)\n\n", len(entries), dirs, files))
	limit := len(entries)
	if limit > maxLines {
		limit = maxLines
	}
	for _, e := range entries[:limit] {
		sb.WriteString(e)
		sb.WriteByte('\n')
	}
	if len(entries) > maxLines {
		sb.WriteString(fmt.Sprintf("... +%d more\n", len(entries)-maxLines))
	}

	result := sb.String()
	return contract.FilterResult{Output: result}, nil
}

func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	plan := contract.ExecutionPlan{Mode: contract.Inherit, Args: args}
	if commandargs.Has(args,"-J","-X","-H","-o","--help","--version","--noreport","--fromfile","--fromtabfile","-a","-s","-h","-D","-p","-u","-g","--du","--dirsfirst","--sort") { return plan,nil }
	plan.Mode=contract.Capture
	return plan,nil
}

