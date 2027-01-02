// Package pipfilter is the shared implementation for pip and python -m pip.
package pipfilter

import (
	"strings"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/commandargs"
	"github.com/prunesh/prunesh/internal/outputfilter"
)

func captures(args []string) bool {
	if len(args) == 0 || commandargs.Has(args, "--format", "--report", "--json", "--help", "-h", "--verbose", "-v", "--quiet", "-q", "--no-input", "--require-virtualenv") {
		return false
	}
	switch args[0] {
	case "install", "download", "wheel", "list":
		return true
	}
	return false
}

// Prepare is the single planning path for pip and python -m pip.
// A user-selected progress mode is preserved; only ordinary invocations
// receive the internal progress suppression flag.
func Prepare(args []string) contract.ExecutionPlan {
	plan := contract.ExecutionPlan{Mode: contract.Inherit, Args: append([]string(nil), args...)}
	if !captures(args) || commandargs.Has(args, "--progress-bar") {
		return plan
	}
	plan.Mode = contract.Capture
	switch args[0] {
	case "install", "download", "wheel":
		plan.Args = append([]string{args[0], "--progress-bar=off"}, args[1:]...)
	}
	return plan
}

func FilterOutput(args []string, output string, exitCode int) string {
	if exitCode != 0 || !captures(args) || output == "" {
		return output
	}
	switch args[0] {
	case "install", "download", "wheel":
		var kept []string
		for _, line := range strings.Split(strings.TrimSuffix(output, "\n"), "\n") {
			t := strings.TrimSpace(line)
			if strings.HasPrefix(t, "Collecting ") || strings.HasPrefix(t, "Downloading ") ||
				strings.HasPrefix(t, "Using cached ") || strings.HasPrefix(t, "Stored in directory: ") {
				continue
			}
			kept = append(kept, line)
		}
		if len(kept) > 0 {
			return strings.Join(kept, "\n") + "\n"
		}
	case "list":
		return outputfilter.Head(output, 52)
	}
	return output
}
