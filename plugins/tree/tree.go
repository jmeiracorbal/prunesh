// Package tree filters `tree` output for Claude Code.
package tree

import (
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
	return contract.ExecutionPlan{Mode: contract.Capture, Args: args}, nil
}

