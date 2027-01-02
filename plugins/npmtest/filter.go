package npmtest

import "strings"

const maxSummaryScan = 30

// filterTestSummary only handles successful executions. Failed commands retain
// their diagnostics at the module boundary; size selection belongs to the proxy.
func filterTestSummary(output string) string {
	summary := extractSummary(strings.Split(strings.TrimRight(output, "\n"), "\n"))
	if len(summary) == 0 {
		return output
	}
	return strings.Join(summary, "\n") + "\n"
}

func extractSummary(lines []string) []string {
	var summary []string
	start := len(lines) - maxSummaryScan
	if start < 0 {
		start = 0
	}
	for i := start; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			continue
		}
		if isSummaryLine(trimmed) {
			summary = append(summary, trimmed)
		}
	}
	return summary
}

func isSummaryLine(line string) bool {
	lower := strings.ToLower(line)
	switch {
	case strings.HasPrefix(lower, "test suites:"):
		return true
	case strings.HasPrefix(lower, "tests:"):
		return true
	case strings.HasPrefix(lower, "test files"):
		return true
	case strings.HasPrefix(lower, "tests "):
		return true
	case strings.Contains(lower, " passed") && strings.Contains(lower, " total"):
		return true
	case strings.HasPrefix(lower, "time:"):
		return true
	case strings.HasPrefix(lower, "duration"):
		return true
	case strings.HasPrefix(lower, "ran "):
		return true
	default:
		return false
	}
}

// IsPackageTest reports whether npm/pnpm args invoke a test script.
func IsPackageTest(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "test":
		return true
	case "run":
		if len(args) < 2 {
			return false
		}
		switch args[1] {
		case "test", "vitest", "jest", "unit", "e2e":
			return true
		}
	}
	return false
}

// IsNpxTest reports whether npx args invoke vitest or jest.
func IsNpxTest(args []string) bool {
	if len(args) == 0 {
		return false
	}
	for _, a := range args {
		base := strings.ToLower(a)
		if base == "vitest" || base == "jest" {
			return true
		}
		if strings.Contains(base, "vitest") || strings.Contains(base, "jest") {
			return true
		}
	}
	return false
}
