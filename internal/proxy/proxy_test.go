package proxy_test

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/prunesh/prunesh/internal/proxy"
	"github.com/prunesh/prunesh/internal/registry"
	"github.com/prunesh/prunesh/plugins/gain"

	_ "github.com/prunesh/prunesh/plugins/git"
	_ "github.com/prunesh/prunesh/plugins/ls"
)

func TestRunGitStatus(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	run("init", "-q")
	run("config", "user.email", "t@t")
	run("config", "user.name", "t")
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "a.go")
	run("commit", "-q", "-m", "init")
	if err := os.WriteFile(filepath.Join(dir, "b.go"), []byte("package b\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	code := proxy.Run("git", []string{"status"})
	_ = w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatal(err)
	}
	_ = r.Close()

	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	out := buf.String()
	// For a single untracked file the native porcelain representation is
	// shorter than the grouped representation and must win NeverWorse.
	if !strings.HasPrefix(out, "## ") || !strings.Contains(out, "?? b.go") {
		t.Fatalf("expected captured porcelain status, got %q", out)
	}

	tr, err := gain.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer tr.Close()
	s, err := tr.GetSummary()
	if err != nil {
		t.Fatal(err)
	}
	if s.TotalCommands != 1 {
		t.Fatalf("gain records: %d", s.TotalCommands)
	}
}

func TestRunUnknown(t *testing.T) {
	code := proxy.Run("echo", []string{"hi"})
	if code != 1 {
		t.Fatalf("exit %d", code)
	}
}

func TestRunLs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir := t.TempDir()
	for i := 0; i < 40; i++ {
		name := filepath.Join(dir, fmt.Sprintf("handler_%02d.go", i))
		if err := os.WriteFile(name, []byte("package p\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "src"), 0o755); err != nil {
		t.Fatal(err)
	}

	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	out := captureStdout(t, func() int { return proxy.Run("ls", nil) })
	if !strings.Contains(out, "files") {
		t.Fatalf("expected compact ls, got %q", out)
	}
	if strings.Count(out, "handler_") > 12 {
		t.Fatalf("expected sampled names, got %q", out)
	}
}

func captureStdout(t *testing.T, fn func() int) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	code := fn()
	_ = w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatal(err)
	}
	_ = r.Close()
	if code != 0 {
		t.Fatalf("exit %d, out %q", code, buf.String())
	}
	return buf.String()
}

func TestRunExecutesTargetOnce(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		wantArgs string
		exitCode int
		wantCompact bool
	}{
		{name: "rewritten", args: []string{"push", "origin"}, wantArgs: "push -q origin\n", wantCompact: true},
		{name: "unchanged", args: []string{"push", "--verbose", "origin"}, wantArgs: "push --verbose origin\n", wantCompact: true},
		{name: "failure", args: []string{"push", "origin"}, wantArgs: "push -q origin\n", exitCode: 23},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			dir := t.TempDir()
			invocations := filepath.Join(dir, "invocations")
			raw := strings.Repeat("actual execution output ", 12) + "\n"
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("PRUNESH_TEST_INVOCATIONS", invocations)
			t.Setenv("PRUNESH_TEST_OUTPUT", raw)
			t.Setenv("PRUNESH_TEST_EXIT", fmt.Sprint(tc.exitCode))
			script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$PRUNESH_TEST_INVOCATIONS\"\nprintf '%s' \"$PRUNESH_TEST_OUTPUT\"\nprintf '%s\\n' 'child diagnostic' >&2\nexit \"$PRUNESH_TEST_EXIT\"\n"
			if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			stdout := filepath.Join(dir, "stdout")
			stderr := filepath.Join(dir, "stderr")
			outFile, err := os.Create(stdout)
			if err != nil {
				t.Fatal(err)
			}
			defer outFile.Close()
			errFile, err := os.Create(stderr)
			if err != nil {
				t.Fatal(err)
			}
			defer errFile.Close()
			oldOut, oldErr := os.Stdout, os.Stderr
			os.Stdout, os.Stderr = outFile, errFile
			code := proxy.Run("git", tc.args)
			os.Stdout, os.Stderr = oldOut, oldErr
			if code != tc.exitCode {
				t.Fatalf("exit = %d, want %d", code, tc.exitCode)
			}
			read := func(path string) string {
				t.Helper()
				b, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				return string(b)
			}
			if got := read(invocations); got != tc.wantArgs {
				t.Fatalf("executions: %q, want exactly %q", got, tc.wantArgs)
			}
			wantOut := raw
			if tc.wantCompact {
				wantOut = "ok\n"
			}
			if got := read(stdout); got != wantOut {
				t.Fatalf("stdout: %q, want %q", got, wantOut)
			}
			if got := read(stderr); got != "child diagnostic\n" {
				t.Fatalf("stderr: %q", got)
			}
			tr, err := gain.Open()
			if err != nil {
				t.Fatal(err)
			}
			defer tr.Close()
			s, err := tr.GetSummary()
			if err != nil {
				t.Fatal(err)
			}
			if s.TotalCommands != 1 || s.TokensIn != registry.EstimateTokens(raw) || s.TokensOut != registry.EstimateTokens(wantOut) {
				t.Fatalf("gain must describe one actual execution: %+v", s)
			}
		})
	}
}

func TestRunRegistryFailureDoesNotExecuteBuiltin(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	// A directory at the database path makes opening the registry fail.
	if err := os.MkdirAll(filepath.Join(home, ".prunesh", "plugins.db"), 0o755); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	marker := filepath.Join(dir, "executed")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("PRUNESH_TEST_MARKER", marker)
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte("#!/bin/sh\nprintf executed > \"$PRUNESH_TEST_MARKER\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if code := proxy.Run("git", []string{"push"}); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("command executed despite registry failure: %v", err)
	}
}
