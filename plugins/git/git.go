// Module git: filters `git` subcommand output for Claude Code.
// Handles: diff, log, status, branch.
package git

import (
	"github.com/prunesh/prunesh/internal/commandargs"
	"context"
	"fmt"
	"strings"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/registry"
)

const (
	maxDiffLines    = 300
	maxHunkLines    = 100
	maxLogDefault   = 10

	maxStatusLines  = 100
	maxBranchList   = 15
	maxStashEntries = 20

)

func init() {
	registry.Register(&Module{})
}

type Module struct{}

func (m *Module) Name() string { return "git" }

func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	plan := contract.ExecutionPlan{Mode: contract.Inherit, Args: args}
	globals, sub, rest, ok := splitGitArgs(args)
	if !ok || commandargs.Has(globals, "-c", "--config-env", "--paginate", "-p") {
		return plan,nil
	}
	switch sub {
	case "status":
		if len(rest)!=0 { return plan,nil }
		plan.Mode=contract.Capture
		plan.Args=append(append([]string{},globals...),"status","--porcelain","-b")
	case "log":
		if len(rest)!=0 { return plan,nil }
		plan.Mode=contract.Capture
		// Limit the displayed history, not the command's selected commits.
	case "diff":
		// Plain paths and revisions, plus staged selection, are human-readable.
		for _,arg:=range rest {
			if strings.HasPrefix(arg,"-") && arg!="--cached" && arg!="--staged" && arg!="--" { return plan,nil }
		}
		plan.Mode=contract.Capture
	case "branch","show":
		if len(rest)==0 { plan.Mode=contract.Capture }
	case "stash":
		if len(rest)==1 && rest[0]=="list" { plan.Mode=contract.Capture }
	}
	return plan,nil
}

func (m *Module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	args := req.Args
	output := req.Output
	_, sub, _, ok := splitGitArgs(args)
	if !ok || req.ExitCode != 0 {
		return contract.FilterResult{Output: output}, nil
	}
	switch sub {
	case "diff":
		return contract.FilterResult{Output: filterDiff(output)}, nil
	case "log":
		return contract.FilterResult{Output: filterLog(output)}, nil
	case "status":
		return contract.FilterResult{Output: filterStatus(output)}, nil
	case "branch":
		return contract.FilterResult{Output: filterBranch(output)}, nil
	case "show":
		return contract.FilterResult{Output: filterShow(output)}, nil
	case "stash":
		return contract.FilterResult{Output: filterStashList(output)}, nil
	default:
		return contract.FilterResult{Output: output}, nil
	}
}

func filterDiff(output string) string {
	if !strings.Contains(output, "diff --git") && !strings.Contains(output, "@@") {
		return capLines(output, maxDiffLines)
	}

	var sb strings.Builder
	hunkShown := 0
	hunkSkipped := 0
	inHunk := false
	totalLines := 0
	truncated := false

	flushSkip := func() {
		if hunkSkipped > 0 {
			fmt.Fprintf(&sb, " ... (%d lines truncated)\n", hunkSkipped)
			truncated = true
			hunkSkipped = 0
		}
	}

	for _, line := range strings.Split(output, "\n") {
		if totalLines >= maxDiffLines {
			truncated = true
			break
		}
		switch {
		case strings.HasPrefix(line, "diff --git"):
			flushSkip()
			file := diffFile(line)
			sb.WriteByte('\n')
			sb.WriteString(file)
			sb.WriteByte('\n')
			inHunk = true
			hunkShown = 0
			totalLines++
		case strings.HasPrefix(line, "index ") || strings.HasPrefix(line, "--- ") ||
			strings.HasPrefix(line, "+++ ") || strings.HasPrefix(line, "new file") ||
			strings.HasPrefix(line, "deleted file") || strings.HasPrefix(line, "old mode") ||
			strings.HasPrefix(line, "new mode"):
			continue
		case strings.HasPrefix(line, "@@"):
			flushSkip()
			sb.WriteByte(' ')
			sb.WriteString(line)
			sb.WriteByte('\n')
			inHunk = true
			hunkShown = 0
			totalLines++
		case inHunk && (strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-") || strings.HasPrefix(line, " ")):
			if strings.HasPrefix(line, "+++") || strings.HasPrefix(line, "---") {
				continue
			}
			if hunkShown < maxHunkLines {
				sb.WriteByte(' ')
				sb.WriteString(line)
				sb.WriteByte('\n')
				hunkShown++
				totalLines++
			} else {
				hunkSkipped++
			}
		}
	}
	flushSkip()
	if truncated {
		sb.WriteString("... (more changes truncated)\n")
	}
	result := sb.String()
	if result == "" || len(result) >= len(output) {
		return capLines(output, maxDiffLines)
	}
	return result
}

func diffFile(line string) string {
	if i := strings.Index(line, " b/"); i >= 0 {
		return line[i+3:]
	}
	fields := strings.Fields(line)
	if len(fields) > 0 {
		return fields[len(fields)-1]
	}
	return line
}

func capLines(output string, max int) string {
	lines := strings.Split(output, "\n")
	if len(lines) <= max {
		return output
	}
	return strings.Join(lines[:max], "\n") + fmt.Sprintf("\n... +%d lines truncated\n", len(lines)-max)
}

func filterLog(output string) string {
	if looksLikeVerboseLog(output) {
		entries := splitLogEntries(output)
		if len(entries) <= maxLogDefault {
			return output
		}
		return strings.Join(entries[:maxLogDefault],"") + fmt.Sprintf("... +%d commits truncated\n",len(entries)-maxLogDefault)
	}
	lines := strings.Split(strings.TrimRight(output,"\n"),"\n")
	if len(lines) <= maxLogDefault { return output }
	return strings.Join(lines[:maxLogDefault],"\n") + fmt.Sprintf("\n... +%d commits truncated\n",len(lines)-maxLogDefault)
}

func looksLikeVerboseLog(output string) bool {
	for _, l := range strings.Split(output, "\n") {
		if l == "" {
			continue
		}
		return strings.HasPrefix(l, "commit ")
	}
	return false
}

func filterStatus(output string) string {
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	if len(lines) == 0 || (len(lines) == 1 && lines[0] == "") {
		return "nothing to commit, working tree clean\n"
	}

	if !isPorcelainStatus(lines) {
		if len(lines) > maxStatusLines {
			return strings.Join(lines[:maxStatusLines], "\n") + fmt.Sprintf("\n... +%d lines\n", len(lines)-maxStatusLines)
		}
		return output
	}

	var branch string
	var modified, untracked, staged []string
	for _, l := range lines {
		if strings.HasPrefix(l, "##") {
			branch = strings.TrimSpace(strings.TrimPrefix(l, "##"))
			continue
		}
		if len(l) < 2 {
			continue
		}
		xy := l[:2]
		path := ""
		if len(l) > 2 {
			path = strings.TrimSpace(l[2:])
		}
		switch {
		case xy == "??":
			untracked = append(untracked, path)
		case xy[0] != ' ' && xy[0] != '?':
			staged = append(staged, path)
			if xy[1] != ' ' && xy[1] != '?' {
				modified = append(modified, path)
			}
		case xy[1] != ' ' && xy[1] != '?':
			modified = append(modified, path)
		}
	}

	var sb strings.Builder
	if branch != "" {
		sb.WriteString("* ")
		sb.WriteString(branch)
		sb.WriteString("\n")
	}
	if len(staged) > 0 {
		sb.WriteString(fmt.Sprintf("Staged (%d): %s\n", len(staged), strings.Join(staged, ", ")))
	}
	if len(modified) > 0 {
		sb.WriteString(fmt.Sprintf("Modified (%d): %s\n", len(modified), strings.Join(modified, ", ")))
	}
	if len(untracked) > 0 {
		if len(untracked) > 10 {
			sb.WriteString(fmt.Sprintf("Untracked (%d): %s ... +%d more\n", len(untracked), strings.Join(untracked[:10], ", "), len(untracked)-10))
		} else {
			sb.WriteString(fmt.Sprintf("Untracked (%d): %s\n", len(untracked), strings.Join(untracked, ", ")))
		}
	}
	if len(staged)+len(modified)+len(untracked) == 0 {
		if branch != "" {
			sb.WriteString("clean — nothing to commit\n")
			return sb.String()
		}
		return output
	}
	return sb.String()
}

func isPorcelainStatus(lines []string) bool {
	sawEntry := false
	for _, l := range lines {
		if l == "" {
			continue
		}
		if strings.HasPrefix(l, "##") {
			continue
		}
		if len(l) < 2 || !isPorcelainCode(l[0]) || !isPorcelainCode(l[1]) {
			return false
		}
		sawEntry = true
	}
	return sawEntry || hasBranchHeader(lines)
}

func hasBranchHeader(lines []string) bool {
	for _, l := range lines {
		if strings.HasPrefix(l, "##") {
			return true
		}
	}
	return false
}

func isPorcelainCode(c byte) bool {
	switch c {
	case ' ', 'M', 'A', 'D', 'R', 'C', 'U', 'T', '?', '!':
		return true
	default:
		return false
	}
}

func splitGitArgs(args []string) (globals []string, sub string, rest []string, ok bool) {
	i := 0
	for i < len(args) {
		a := args[i]
		switch {
		case a == "-C" || a == "-c" || a == "--git-dir" || a == "--work-tree":
			if i+1 >= len(args) {
				return nil, "", nil, false
			}
			globals = append(globals, a, args[i+1])
			i += 2
		case strings.HasPrefix(a, "--git-dir=") || strings.HasPrefix(a, "--work-tree="):
			globals = append(globals, a)
			i++
		case a == "--no-pager" || a == "--no-optional-locks" || a == "--bare" || a == "--literal-pathspecs":
			globals = append(globals, a)
			i++
		default:
			if strings.HasPrefix(a, "-") {
				return nil, "", nil, false
			}
			return globals, a, args[i+1:], true
		}
	}
	return globals, "", nil, false
}

func filterBranch(output string) string {
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	var branches []string
	var current string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		if strings.HasPrefix(l, "* ") {
			current = strings.TrimPrefix(l, "* ")
		} else {
			// Skip remote-tracking branches to reduce noise
			if !strings.Contains(l, "->") {
				branches = append(branches, l)
			}
		}
	}
	var sb strings.Builder
	if current != "" {
		sb.WriteString(fmt.Sprintf("current: %s\n", current))
	}
	if len(branches) > 0 {
		n := len(branches)
		shown := branches
		if n > maxBranchList {
			shown = branches[:maxBranchList]
			sb.WriteString(fmt.Sprintf("local (%d): %s ... +%d more\n", n, strings.Join(shown, ", "), n-maxBranchList))
		} else {
			sb.WriteString(fmt.Sprintf("local (%d): %s\n", n, strings.Join(shown, ", ")))
		}
	}
	result := sb.String()
	if result == "" {
		return output
	}
	return result
}

func filterShow(output string) string {
	if strings.Contains(output, "diff --git") || strings.Contains(output, "@@") {
		return filterDiff(output)
	}
	return capLines(output, maxDiffLines)
}

func filterStashList(output string) string {
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	var entries []string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l != "" {
			entries = append(entries, l)
		}
	}
	if len(entries) <= maxStashEntries {
		return output
	}
	var sb strings.Builder
	for _, e := range entries[:maxStashEntries] {
		sb.WriteString(e)
		sb.WriteByte('\n')
	}
	sb.WriteString(fmt.Sprintf("... +%d more\n", len(entries)-maxStashEntries))
	return sb.String()
}

func splitLogEntries(output string) []string {
	var entries []string
	var current strings.Builder
	for _, line := range strings.Split(output, "\n") {
		if strings.HasPrefix(line, "commit ") && current.Len() > 0 {
			entries = append(entries, current.String())
			current.Reset()
		}
		current.WriteString(line)
		current.WriteString("\n")
	}
	if current.Len() > 0 {
		entries = append(entries, current.String())
	}
	return entries
}

