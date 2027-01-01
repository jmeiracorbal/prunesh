package proxy_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/prunesh/prunesh/internal/proxy"
	"github.com/prunesh/prunesh/internal/registry"

	_ "github.com/prunesh/prunesh/plugins/find"
	_ "github.com/prunesh/prunesh/plugins/grep"
	_ "github.com/prunesh/prunesh/plugins/rg"
)

// runCaptured feeds a captured-output fixture through the real proxy.
// The fixture executable is invoked once with the plan's effective arguments.
func runCaptured(t *testing.T, command, raw string) (bool, string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("PRUNESH_TEST_OUTPUT", raw)
	t.Setenv("PRUNESH_TEST_INVOCATIONS", filepath.Join(dir, "calls"))
	words := strings.Fields(command)
	script := "#!/bin/sh\nprintf 'call\\n' >> \"$PRUNESH_TEST_INVOCATIONS\"\nprintf '%s' \"$PRUNESH_TEST_OUTPUT\"\n"
	if err := os.WriteFile(filepath.Join(dir, words[0]), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	out := captureStdout(t, func() int { return proxy.Run(words[0], words[1:]) })
	calls, err := os.ReadFile(filepath.Join(dir, "calls"))
	if err != nil || string(calls) != "call\n" {
		t.Fatalf("target executions: %q, %v", calls, err)
	}
	return raw != out, out
}

func reportGain(t *testing.T, label, before, after string) {
	t.Helper()
	tokBefore := registry.EstimateTokens(before)
	tokAfter := registry.EstimateTokens(after)
	saved := tokBefore - tokAfter
	pct := 0.0
	if tokBefore > 0 {
		pct = float64(saved) / float64(tokBefore) * 100
	}
	t.Logf("%s: %d tokens → %d tokens  (saved %d, %.0f%%)", label, tokBefore, tokAfter, saved, pct)
}

// ── find ─────────────────────────────────────────────────────────────────────

func TestFindCompression(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 150; i++ {
		fmt.Fprintf(&sb, "./src/module_%03d/handler.go\n", i)
	}
	raw := sb.String()

	modified, out := runCaptured(t, "find . -name '*.go'", raw)
	if !modified {
		t.Fatal("expected proxy to modify output")
	}

	compressed := out
	reportGain(t, "find (150 paths)", raw, compressed)

	if len(compressed) >= len(raw) {
		t.Errorf("expected compressed output to be shorter than raw (%d >= %d)", len(compressed), len(raw))
	}
	if !strings.Contains(compressed, "150") {
		t.Error("expected result count in compressed output")
	}
	if !strings.Contains(compressed, ".go") {
		t.Error("expected extension summary in compressed output")
	}
}

func TestFindEmptyOutput(t *testing.T) {
	modified, out := runCaptured(t, "find . -name '*.rs'", "")
	// empty output: proxy leaves output unchanged (nothing to compress)
	if modified {
		t.Errorf("empty find output should not be modified, got: %s", out)
	}
}

func TestFindSmallOutput(t *testing.T) {
	raw := "./main.go\n./go.mod\n"
	modified, _ := runCaptured(t, "find . -name '*.go'", raw)
	if modified {
		t.Error("small find output should not be modified when reformatted result is larger")
	}
}

// ── ls ───────────────────────────────────────────────────────────────────────

func TestLsSmallOutput(t *testing.T) {
	// small output: reformatted result is larger than raw, so the proxy returns original
	lines := []string{
		"cmd/", "internal/", "modules/",
		"main.go", "go.mod", "go.sum", "README.md",
		"Makefile", "Dockerfile", "LICENSE",
	}
	raw := strings.Join(lines, "\n") + "\n"

	modified, _ := runCaptured(t, "ls", raw)
	if modified {
		t.Error("small ls output should not be modified (reformatted result would be larger)")
	}
}

func TestLsLargeOutputCompressed(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&sb, "handler_%02d.go\n", i)
	}
	for i := 0; i < 20; i++ {
		fmt.Fprintf(&sb, "handler_%02d_test.go\n", i)
	}
	for i := 0; i < 10; i++ {
		fmt.Fprintf(&sb, "module_%02d/\n", i)
	}
	raw := sb.String()

	modified, out := runCaptured(t, "ls", raw)
	if !modified {
		t.Fatal("large ls output should compact to counts and samples")
	}
	compressed := out
	reportGain(t, "ls (70 entries)", raw, compressed)
	if len(compressed) >= len(raw) {
		t.Errorf("expected compressed ls output to be shorter (%d >= %d)", len(compressed), len(raw))
	}
	if !strings.Contains(compressed, "40") && !strings.Contains(compressed, "files") {
		t.Errorf("expected file count, got: %s", compressed)
	}
}

// ── grep ─────────────────────────────────────────────────────────────────────

func TestGrepCompression(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 250; i++ {
		fmt.Fprintf(&sb, "src/file_%03d.go:%d:    return fmt.Errorf(\"token error: %d\")\n", i%20, i+1, i)
	}
	raw := sb.String()

	modified, out := runCaptured(t, "grep -rn 'Errorf' src/", raw)
	if !modified {
		t.Fatal("expected proxy to modify output")
	}

	compressed := out
	reportGain(t, "grep (250 matches)", raw, compressed)

	if len(compressed) >= len(raw) {
		t.Errorf("expected compressed output to be shorter (%d >= %d)", len(compressed), len(raw))
	}
	if !strings.Contains(compressed, "250") {
		t.Error("expected match count in compressed output")
	}
}

// ── git ──────────────────────────────────────────────────────────────────────

func TestGitDiffCompression(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("diff --git a/main.go b/main.go\n")
	sb.WriteString("index abc..def 100644\n")
	for i := 0; i < 400; i++ {
		fmt.Fprintf(&sb, "+\tfmt.Println(\"line %d added\")\n", i)
	}
	raw := sb.String()

	modified, out := runCaptured(t, "git diff", raw)
	if !modified {
		t.Fatal("expected proxy to modify output")
	}

	compressed := out
	reportGain(t, "git diff (400 lines)", raw, compressed)

	if len(compressed) >= len(raw) {
		t.Errorf("expected compressed output to be shorter (%d >= %d)", len(compressed), len(raw))
	}
	if !strings.Contains(compressed, "truncated") {
		t.Error("expected truncation notice in output")
	}
}

func TestGitStatusSmallOutput(t *testing.T) {
	raw := " M internal/hook/post_tool_use.go\n M README.md\n?? plugin/\n?? docs/\n"

	modified, out := runCaptured(t, "git status", raw)
	if !modified {
		return
	}
	compressed := out
	if registry.EstimateTokens(compressed) > registry.EstimateTokens(raw) {
		t.Fatal("modified status must not use more tokens than raw")
	}
}

func TestGitStatusCompression(t *testing.T) {
	// large status: many files should compress into category summary
	var sb strings.Builder
	for i := 0; i < 15; i++ {
		fmt.Fprintf(&sb, " M internal/module_%02d/handler.go\n", i)
	}
	for i := 0; i < 8; i++ {
		fmt.Fprintf(&sb, "A  internal/module_%02d/new_file.go\n", i)
	}
	for i := 0; i < 20; i++ {
		fmt.Fprintf(&sb, "?? tmp/cache_%02d.json\n", i)
	}
	raw := sb.String()

	modified, out := runCaptured(t, "git status", raw)
	if !modified {
		t.Fatal("expected proxy to compress large git status output")
	}

	compressed := out
	reportGain(t, "git status (43 files)", raw, compressed)

	if len(compressed) >= len(raw) {
		t.Errorf("expected compressed output to be shorter (%d >= %d)", len(compressed), len(raw))
	}
	if !strings.Contains(compressed, "Modified") {
		t.Error("expected Modified section")
	}
	if !strings.Contains(compressed, "Staged") {
		t.Error("expected Staged section")
	}
	if !strings.Contains(compressed, "Untracked") {
		t.Error("expected Untracked section")
	}
}

func TestGitLogCompression(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 80; i++ {
		fmt.Fprintf(&sb, "commit abc%04d\nAuthor: Dev <dev@example.com>\nDate: Mon Jan 1 00:00:00 2024\n\n    fix: change %d\n\n", i, i)
	}
	raw := sb.String()

	modified, out := runCaptured(t, "git log", raw)
	if !modified {
		t.Fatal("expected proxy to modify git log output")
	}

	compressed := out
	reportGain(t, "git log (80 commits)", raw, compressed)

	if len(compressed) >= len(raw) {
		t.Errorf("expected compressed output to be shorter (%d >= %d)", len(compressed), len(raw))
	}
}

// ── rg ────────────────────────────────────────────────────────────────────────

func TestRgCompressionHeading(t *testing.T) {
	// rg default output: heading format (bare filename + match lines)
	var sb strings.Builder
	for i := 0; i < 20; i++ {
		fmt.Fprintf(&sb, "src/module_%02d/handler.go\n", i)
		for j := 0; j < 15; j++ {
			fmt.Fprintf(&sb, "%d:    return fmt.Errorf(\"token error %d-%d\")\n", j+1, i, j)
		}
		sb.WriteString("\n")
	}
	raw := sb.String()

	modified, out := runCaptured(t, "rg 'Errorf' src/", raw)
	if !modified {
		t.Fatal("expected proxy to modify rg output")
	}

	compressed := out
	reportGain(t, "rg heading (20 files × 15 matches)", raw, compressed)

	if len(compressed) >= len(raw) {
		t.Errorf("expected compressed output to be shorter (%d >= %d)", len(compressed), len(raw))
	}
	if !strings.Contains(compressed, "300") {
		t.Error("expected total match count in compressed output")
	}
	if !strings.Contains(compressed, "20") {
		t.Error("expected file count in compressed output")
	}
}

func TestRgFlatFormat(t *testing.T) {
	// rg --no-heading output: file:line:content (same as grep -n)
	var sb strings.Builder
	for i := 0; i < 15; i++ {
		for j := 0; j < 12; j++ {
			fmt.Fprintf(&sb, "src/file_%02d.go:%d:    return fmt.Errorf(\"error %d\")\n", i, j+1, j)
		}
	}
	raw := sb.String()

	modified, out := runCaptured(t, "rg --no-heading 'Errorf' src/", raw)
	if !modified {
		t.Fatal("expected proxy to modify rg flat output")
	}

	compressed := out
	reportGain(t, "rg flat (15 files × 12 matches)", raw, compressed)

	if len(compressed) >= len(raw) {
		t.Errorf("expected compressed output to be shorter (%d >= %d)", len(compressed), len(raw))
	}
	if !strings.Contains(compressed, "180") {
		t.Error("expected total match count in compressed output")
	}
}

func TestRgSmallOutput(t *testing.T) {
	raw := "src/main.go\n5:    return fmt.Errorf(\"error\")\n\n"
	modified, _ := runCaptured(t, "rg 'Errorf' src/", raw)
	if modified {
		t.Error("small rg output should not be modified")
	}
}

func TestProxyGitDiffSavings(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("diff --git a/main.go b/main.go\nindex abc..def 100644\n")
	for i := 0; i < 400; i++ {
		fmt.Fprintf(&sb, "+\tfmt.Println(\"line %d added\")\n", i)
	}
	raw := sb.String()

	modified, out := runCaptured(t, "git diff", raw)
	if !modified {
		t.Fatal("expected git diff to be filtered")
	}

	before, after := registry.EstimateTokens(raw), registry.EstimateTokens(out)
	if after*100 > before*60 {
		t.Fatalf("git diff saved less than 40%%: %d → %d", before, after)
	}
}
