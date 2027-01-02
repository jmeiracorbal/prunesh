package shell

import (
	"testing"

	_ "github.com/prunesh/prunesh/plugins/cargo"
	_ "github.com/prunesh/prunesh/plugins/find"
	_ "github.com/prunesh/prunesh/plugins/go"
	_ "github.com/prunesh/prunesh/plugins/git"
	_ "github.com/prunesh/prunesh/plugins/grep"
	_ "github.com/prunesh/prunesh/plugins/ls"
	_ "github.com/prunesh/prunesh/plugins/docker"
	_ "github.com/prunesh/prunesh/plugins/gh"
	_ "github.com/prunesh/prunesh/plugins/kubectl"
	_ "github.com/prunesh/prunesh/plugins/pip"
	_ "github.com/prunesh/prunesh/plugins/npmtest"
	_ "github.com/prunesh/prunesh/plugins/pytest"
	_ "github.com/prunesh/prunesh/plugins/python"
	_ "github.com/prunesh/prunesh/plugins/readcmd"
	_ "github.com/prunesh/prunesh/plugins/rg"
	_ "github.com/prunesh/prunesh/plugins/tree"
)

func TestRewriteNpmTest(t *testing.T) {
	got, ok := rewriteForTest(t, "npm test", "prunesh")
	if !ok || got != "prunesh npm test" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
}

func TestRewriteDockerPS(t *testing.T) {
	got, ok := rewriteForTest(t, "docker ps", "prunesh")
	if !ok || got != "prunesh docker ps" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
}

func TestRewritePytest(t *testing.T) {
	got, ok := rewriteForTest(t, "pytest -v", "prunesh")
	if !ok || got != "prunesh pytest -v" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
}

func TestRewritePythonMPytest(t *testing.T) {
	got, ok := rewriteForTest(t, "python -m pytest", "prunesh")
	if !ok || got != "prunesh python -m pytest" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
	got, ok = rewriteForTest(t, "python3 -m pytest tests/", "prunesh")
	if !ok || got != "prunesh python3 -m pytest tests/" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
}

func TestRewriteCargoTest(t *testing.T) {
	got, ok := rewriteForTest(t, "cargo test", "prunesh")
	if !ok || got != "prunesh cargo test" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
}

func TestRewriteGoTest(t *testing.T) {
	got, ok := rewriteForTest(t, "go test ./...", "prunesh")
	if !ok || got != "prunesh go test ./..." {
		t.Fatalf("got %q ok=%v", got, ok)
	}
}

func TestRewriteGitStatus(t *testing.T) {
	got, ok := rewriteForTest(t, "git status", "prunesh")
	if !ok || got != "prunesh git status" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
}

func TestRewritePrefixes(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"/usr/bin/git status", "prunesh /usr/bin/git status"},
		{"VAR=1 git status", "VAR=1 prunesh git status"},
		{"git -C /tmp status", "prunesh git -C /tmp status"},
	}
	for _, tc := range cases {
		got, ok := rewriteForTest(t, tc.in, "prunesh")
		if !ok || got != tc.want {
			t.Errorf("%q: got %q ok=%v want %q", tc.in, got, ok, tc.want)
		}
	}
}

func TestRewriteUnregistered(t *testing.T) {
	_, ok := rewriteForTest(t, "echo hi", "prunesh")
	if ok {
		t.Fatal("echo should not be rewritten")
	}
}

func TestRewriteAlreadyPrunesh(t *testing.T) {
	_, ok := rewriteForTest(t, "prunesh git status", "prunesh")
	if ok {
		t.Fatal("already-proxied command should not be rewritten")
	}
}

func TestRewriteEmptyBin(t *testing.T) {
	_, ok := rewriteForTest(t, "git status", "")
	if ok {
		t.Fatal("empty prunesh path must not rewrite")
	}
}

func TestRewritePipelineLastGrep(t *testing.T) {
	got, ok := rewriteForTest(t, "cat foo | grep bar", "prunesh")
	if !ok || got != "cat foo | prunesh grep bar" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
}

func TestRewritePipelineGitPass(t *testing.T) {
	_, ok := rewriteForTest(t, "git status | head", "prunesh")
	if ok {
		t.Fatal("unsafe pipeline last stage must pass through")
	}
}

func TestRewriteAnd(t *testing.T) {
	got, ok := rewriteForTest(t, "cd /tmp && git status", "prunesh")
	if !ok || got != "cd /tmp && prunesh git status" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
}

func TestRewriteRedirectPass(t *testing.T) {
	_, ok := rewriteForTest(t, "git status > /tmp/out", "prunesh")
	if ok {
		t.Fatal("redirects must pass through")
	}
}

func TestRewriteRegisteredModules(t *testing.T) {
	cases := []struct{ in, want string }{
		{"ls", "prunesh ls"},
		{"ls -la /tmp", "prunesh ls -la /tmp"},
		{"find . -name '*.go'", "prunesh find . -name '*.go'"},
		{"grep -n foo src", "prunesh grep -n foo src"},
		{"rg Error src", "prunesh rg Error src"},
		{"cat main.go", "prunesh cat main.go"},
		{"head -n 10 main.go", "prunesh head -n 10 main.go"},
		{"tree -L 2", "prunesh tree -L 2"},
	}
	for _, tc := range cases {
		got, ok := rewriteForTest(t, tc.in, "prunesh")
		if !ok || got != tc.want {
			t.Errorf("%q: got %q ok=%v want %q", tc.in, got, ok, tc.want)
		}
	}
}

func TestRegisteredCommandsRoutedToProxy(t *testing.T) {
	for _, tc := range []struct {
		command string
		want bool
	}{
		{"docker pull nginx", true},
		{"docker logs --follow web", true},
		{"docker exec -it web sh", true},
		{"docker ps --format json", true},
		{"kubectl -n default get pods", true},
		{"kubectl get pods -ojson", true},
		{"kubectl logs -f web", true},
		{"kubectl exec -it web -- sh", true},
		{"gh -R owner/repo pr list", true},
		{"gh pr checks --watch", true},
		{"gh pr list --json number", true},
		{"gh run view --log-failed", true},
		{"pip install requests", true},
		{"pip uninstall requests", true},
		{"pip list --format=json", true},
		{"python -m pip install requests", true},
		{"python app.py -m pip", true},
		{"npm ci", true},
		{"npm audit --json", true},
		{"npm test -- --watch", true},
	} {
		t.Run(tc.command, func(t *testing.T) {
			got, ok := rewriteForTest(t, tc.command, "prunesh")
			if ok != tc.want {
				t.Fatalf("rewrite = %q, %v; want %v", got, ok, tc.want)
			}
			if ok && got != "prunesh "+tc.command {
				t.Fatalf("rewrite changed original arguments: %q", got)
			}
		})
	}
}

// rewriteForTest fails on an unexpected resolution error.
func rewriteForTest(t *testing.T, command, binary string) (string, bool) {
	t.Helper()
	out, changed, err := Rewrite(command, binary)
	if err != nil {
		t.Fatal(err)
	}
	return out, changed
}

func TestRewritePreservesShellSpelling(t *testing.T) {
	cases:=[]struct{in,want string}{
		{"  git  status  ", "  prunesh git  status  "},
		{"VAR=\"$HOME\" git status", "VAR=\"$HOME\" prunesh git status"},
		{"rg \"$pattern\" ./src/*.go", "prunesh rg \"$pattern\" ./src/*.go"},
		{"cd /tmp &&  \"/usr/bin/git\" status", "cd /tmp &&  prunesh \"/usr/bin/git\" status"},
		{"git status;  ls", "prunesh git status;  prunesh ls"},
	}
	for _,tc:=range cases {
		got,ok:=rewriteForTest(t,tc.in,"prunesh")
		if !ok||got!=tc.want { t.Errorf("%q => %q, want %q",tc.in,got,tc.want) }
	}
}

func TestUnsupportedShellSyntaxRemainsNative(t *testing.T) {
	for _,cmd:=range []string{"sudo git status","sudo /usr/bin/git status","env git status","git status > out","git status # comment","if true; then git status; fi","git status\nls","(git status)"} {
		if got,changed:=rewriteForTest(t,cmd,"prunesh");changed { t.Errorf("unsafe rewrite %q => %q",cmd,got) }
	}
}

func TestRewritePreservesPipelineAndAssignmentBytes(t *testing.T) {
	cases := []struct{ in, want string }{
		{"cat file |  rg needle && git status;", "cat file |  prunesh rg needle && prunesh git status;"},
		{"echo x |& /usr/bin/grep x", "echo x |& prunesh /usr/bin/grep x"},
		{"VAR=1  git status", "VAR=1  prunesh git status"},
		{"git status ''", "prunesh git status ''"},
	}
	for _, tc := range cases {
		got, changed := rewriteForTest(t, tc.in, "prunesh")
		if !changed || got != tc.want { t.Errorf("%q => %q, want %q",tc.in,got,tc.want) }
	}
}

func TestRewriteDoesNotGuessDynamicOrMalformedCommands(t *testing.T) {
	for _, cmd := range []string{"git status &&", "git status |", "echo x | | rg x", "echo x | if true; then git status; fi", "'VAR=1' git status", "$BIN/git status"} {
		if got,changed:=rewriteForTest(t,cmd,"prunesh"); changed {
			t.Errorf("unexpected rewrite: %q => %q",cmd,got)
		}
	}
}
