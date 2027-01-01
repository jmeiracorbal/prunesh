// Package pipfilter is the shared implementation for pip and python -m pip.
package pipfilter

import (
	"strings"

	"github.com/prunesh/prunesh/internal/commandargs"
	"github.com/prunesh/prunesh/internal/outputfilter"
)

func Captures(args []string) bool {
	if len(args) == 0 || commandargs.Has(args, "--format", "--report", "--json", "--help", "-h", "--verbose", "-v", "--quiet", "-q", "--no-input", "--require-virtualenv") {
		return false
	}
	switch args[0] {
	case "install", "download", "wheel", "list":
		return true
	}
	return false
}

func Rewrite(args []string) ([]string, bool) {
	if !Captures(args) || commandargs.Has(args, "--progress-bar", "--quiet", "-q") {
		return nil, false
	}
	switch args[0] {
	case "install", "download", "wheel":
		out := append([]string{args[0], "--progress-bar=off"}, args[1:]...)
		return out, true
	}
	return nil, false
}

func FilterOutput(args []string, output string, exitCode int) string {
	if exitCode != 0 || !Captures(args) || output == "" {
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
