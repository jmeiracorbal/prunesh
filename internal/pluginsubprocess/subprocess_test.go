package pluginsubprocess_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/pluginsubprocess"
)

const compliantSrc = `package main

import (
	"context"
	"errors"
	"os"

	"github.com/prunesh/prunesh/contract"
)

type module struct{}

func (module) Name() string { return "example" }

func (module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	if len(req.Args) > 0 && req.Args[0] == "prepare-error" {
		return contract.ExecutionPlan{}, errors.New("prepare rejected")
	}
	return contract.ExecutionPlan{Mode: contract.Capture, Args: req.Args}, nil
}

func (module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	if req.Output == "filter-error" {
		return contract.FilterResult{}, errors.New("filter rejected")
	}
	return contract.FilterResult{Output: req.Output}, nil
}

func main() {
	if err := contract.Serve(context.Background(), module{}, os.Stdin, os.Stdout); err != nil {
		os.Exit(1)
	}
}
`

func buildBinary(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	srcFile := filepath.Join(dir, "main.go")
	if err := os.WriteFile(srcFile, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "stub")
	out, err := exec.Command("go", "build", "-o", bin, srcFile).CombinedOutput()
	if err != nil {
		t.Fatalf("build stub: %v\n%s", err, out)
	}
	return bin
}

func TestContractAndExplicitErrors(t *testing.T) {
	bin := buildBinary(t, compliantSrc)
	desc, err := pluginsubprocess.Inspect(bin)
	if err != nil || desc.Name != "example" {
		t.Fatalf("inspect: %+v, %v", desc, err)
	}
	m := pluginsubprocess.NewModule("example", bin)
	ctx := context.Background()
	if _, err := m.Prepare(ctx, contract.PrepareRequest{Args: []string{"prepare-error"}}); err == nil || !strings.Contains(err.Error(), "prepare rejected") {
		t.Fatalf("expected prepare error, got %v", err)
	}
	if _, err := m.Filter(ctx, contract.FilterRequest{Output: "filter-error"}); err == nil || !strings.Contains(err.Error(), "filter rejected") {
		t.Fatalf("expected filter error, got %v", err)
	}
}

func TestInspectRejectsOldProtocol(t *testing.T) {
	bin := buildBinary(t, `package main
import "fmt"
func main() { fmt.Println("{}") }
`)
	if _, err := pluginsubprocess.Inspect(bin); err == nil {
		t.Fatal("old protocol accepted")
	}
}

func TestFilterRejectsMissingOutput(t *testing.T) {
	bin := buildBinary(t, `package main
import ("encoding/json"; "os")
func main() {
	var req map[string]json.RawMessage
	json.NewDecoder(os.Stdin).Decode(&req)
	res := map[string]any{"protocol":"stdin/v2"}
	if _, ok := req["describe"]; ok {
		res["description"] = map[string]string{"name":"example"}
	} else if _, ok := req["prepare"]; ok {
		res["plan"] = map[string]any{"mode":"capture", "args":[]string{"probe"}, "env":[]string{}}
	} else {
		res["result"] = map[string]any{}
	}
	json.NewEncoder(os.Stdout).Encode(res)
}
`)
	desc, err := pluginsubprocess.Inspect(bin)
	if err != nil || desc.Name != "example" { t.Fatalf("inspect: %+v, %v", desc, err) }
	m := pluginsubprocess.NewModule(desc.Name, bin)
	if _, err := m.Filter(context.Background(), contract.FilterRequest{Output:"actual", ExitCode:0}); err == nil {
		t.Fatal("missing filter output accepted")
	}
}

func TestContextCancellation(t *testing.T) {
	bin := buildBinary(t, `package main
import "time"
func main() { time.Sleep(30*time.Second) }
`)
	m := pluginsubprocess.NewModule("example", bin)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := m.Prepare(ctx, contract.PrepareRequest{}); err == nil {
		t.Fatal("expected cancelled call")
	}
	if time.Since(start) > 3*time.Second {
		t.Fatal("subprocess was not cancelled promptly")
	}
}

func TestInspectEmptyPath(t *testing.T) {
	if _, err := pluginsubprocess.Inspect(""); err == nil {
		t.Fatal("empty binary path accepted")
	}
}
