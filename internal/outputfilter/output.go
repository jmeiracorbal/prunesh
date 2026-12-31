// Package outputfilter provides shared deterministic text primitives.
package outputfilter

import (
	"fmt"
	"strings"
)

// Head bounds a listing and explicitly reports omissions.
func Head(output string, limit int) string {
	lines := strings.Split(strings.TrimSuffix(output, "\n"), "\n")
	if len(lines) <= limit {
		return output
	}
	return strings.Join(lines[:limit], "\n") + fmt.Sprintf("\n... (%d lines omitted)\n", len(lines)-limit)
}

// Tail bounds finite logs and explicitly reports omitted earlier lines.
func Tail(output string, limit int) string {
	lines := strings.Split(strings.TrimSuffix(output, "\n"), "\n")
	if len(lines) <= limit {
		return output
	}
	return fmt.Sprintf("... (%d earlier lines omitted)\n", len(lines)-limit) + strings.Join(lines[len(lines)-limit:], "\n") + "\n"
}
