// Package docker filters finite Docker command output.
package docker

import (
	"context"
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/prunesh/prunesh/internal/commandargs"
	"github.com/prunesh/prunesh/internal/outputfilter"
	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/registry"
)

const (
	maxPSRows    = 25
	maxImageRows = 30
	maxLogLines  = 100
)

func init() {
	registry.Register(&Module{})
}

type Module struct{}

func (m *Module) Name() string { return "docker" }

// captures restricts buffering to finite, human-readable Docker commands.
func (m *Module) captures(args []string) bool {
	sub, rest := dockerCommand(args)
	if commandargs.Has(rest, "--format", "--quiet", "-q", "--help") {
		return false
	}
	switch sub {
	case "ps", "images", "inspect", "pull":
		return true
	case "logs":
		return !commandargs.Has(rest, "--follow", "-f", "--tail", "-n", "--since", "--until")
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
	sub, _ := dockerCommand(args)
	switch sub {
	case "ps":
		return contract.FilterResult{Output: filterPS(output)}, nil
	case "images":
		return contract.FilterResult{Output: filterImages(output)}, nil
	case "logs":
		return contract.FilterResult{Output: outputfilter.Tail(output, maxLogLines)}, nil
	case "inspect":
		var compact bytes.Buffer
		if err := json.Compact(&compact, []byte(output)); err != nil {
			return contract.FilterResult{Output: output}, nil
		}
		return contract.FilterResult{Output: compact.String() + "\n"}, nil
	case "pull":
		return contract.FilterResult{Output: filterPull(output)}, nil
	}
	return contract.FilterResult{Output: output}, nil
}

func dockerCommand(args []string) (string, []string) {
	sub, rest := commandargs.Split(args,
		[]string{"--config", "--context", "-c", "--host", "-H", "--log-level", "-l", "--tlscacert", "--tlscert", "--tlskey"},
		[]string{"--debug", "-D", "--tls", "--tlsverify"})
	if sub == "compose" {
		child, remaining := commandargs.Split(rest,
			[]string{"--file", "-f", "--project-name", "-p", "--project-directory", "--env-file", "--profile"},
			[]string{"--compatibility", "--dry-run"})
		switch child {
		case "ps", "logs", "pull":
			return child, remaining
		}
		return "", nil
	}
	if sub == "container" || sub == "image" {
		child, remaining := commandargs.Split(rest, nil, nil)
		switch {
		case sub == "container" && (child == "ls" || child == "list" || child == "ps"):
			return "ps", remaining
		case sub == "image" && (child == "ls" || child == "list"):
			return "images", remaining
		case child == "inspect", sub == "container" && child == "logs", sub == "image" && child == "pull":
			return child, remaining
		}
		return "", nil
	}
	return sub, rest
}

func filterPull(output string) string {
	lines := strings.Split(strings.TrimSuffix(output, "\n"), "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		_, status, found := strings.Cut(strings.TrimSpace(line), ": ")
		if found {
			switch status {
			case "Pulling fs layer", "Waiting", "Verifying Checksum", "Download complete", "Pull complete", "Already exists":
				continue
			}
		}
		kept = append(kept, line)
	}
	if len(kept) == 0 {
		return output
	}
	return strings.Join(kept, "\n") + "\n"
}

func filterPS(output string) string {
	return filterTable(output, maxPSRows, []string{"NAME", "STATUS", "PORTS"}, [][]string{{"NAME", "NAMES"}, {"STATUS"}, {"PORTS"}})
}

func filterImages(output string) string {
	return filterTable(output, maxImageRows, []string{"REPOSITORY", "TAG", "SIZE"}, [][]string{{"REPOSITORY"}, {"TAG"}, {"SIZE"}})
}

// filterTable projects recognized Docker tables. Non-table output (including
// user-configured JSON or an unknown table schema) is left intact.
func filterTable(output string, limit int, headers []string, aliases [][]string) string {
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	if len(lines) <= 1 {
		return output
	}
	columns := splitFields(lines[0])
	indexes := make([]int, len(aliases))
	for i, names := range aliases {
		indexes[i] = -1
		for j, column := range columns {
			for _, name := range names {
				if strings.EqualFold(column, name) {
					indexes[i] = j
				}
			}
		}
		if indexes[i] < 0 {
			return output
		}
	}
	var rows []string
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := splitFields(line)
		if len(fields) != len(columns) {
			return output
		}
		row := make([]string, len(indexes))
		for i, index := range indexes {
			row[i] = fields[index]
		}
		rows = append(rows, strings.Join(row, "\t"))
	}
	if len(rows) == 0 {
		return output
	}
	var result strings.Builder
	result.WriteString(strings.Join(headers, "\t") + "\n")
	shown := min(len(rows), limit)
	result.WriteString(strings.Join(rows[:shown], "\n") + "\n")
	if shown < len(rows) {
		fmt.Fprintf(&result, "... +%d more\n", len(rows)-shown)
	}
	return result.String()
}

var columnSeparator = regexp.MustCompile(` {2,}|\t+`)

func splitFields(line string) []string {
	return columnSeparator.Split(strings.TrimSpace(line), -1)
}

func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	if !m.captures(args) {
		return contract.ExecutionPlan{Mode: contract.Inherit, Args: args}, nil
	}
	return contract.ExecutionPlan{Mode: contract.Capture, Args: args}, nil
}

