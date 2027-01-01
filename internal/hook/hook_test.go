package hook_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/prunesh/prunesh/internal/hook"
	"github.com/prunesh/prunesh/internal/registry"
)

// ── Helpers ───────────────────────────────────────────────────────────────────

func bashPayload(command, output string) string {
	toolInput, _ := json.Marshal(map[string]string{"command": command})
	toolResp, _ := json.Marshal(map[string]interface{}{"stdout": output, "stderr": "", "interrupted": false})
	p, _ := json.Marshal(map[string]json.RawMessage{
		"tool_name":     json.RawMessage(`"Bash"`),
		"tool_input":    toolInput,
		"tool_response": toolResp,
	})
	return string(p)
}

func readPayload(filePath, content string) string {
	toolInput, _ := json.Marshal(map[string]string{"file_path": filePath})
	toolResp, _ := json.Marshal([]map[string]string{{"type": "text", "text": content}})
	p, _ := json.Marshal(map[string]json.RawMessage{
		"tool_name":     json.RawMessage(`"Read"`),
		"tool_input":    toolInput,
		"tool_response": toolResp,
	})
	return string(p)
}

func mcpPayload(toolName, text string) string {
	toolResp, _ := json.Marshal([]map[string]string{{"type": "text", "text": text}})
	name, _ := json.Marshal(toolName)
	p, _ := json.Marshal(map[string]json.RawMessage{
		"tool_name":     name,
		"tool_input":    json.RawMessage(`{}`),
		"tool_response": toolResp,
	})
	return string(p)
}

func runHook(t *testing.T, payload string) (modified bool, output string) {
	t.Helper()
	var out bytes.Buffer
	ok, err := hook.Run(strings.NewReader(payload), &out, hook.AgentClaudeCode)
	if err != nil {
		t.Fatalf("hook.Run error: %v", err)
	}
	return ok, out.String()
}

func extractMCPOutput(t *testing.T, raw string) string {
	t.Helper()
	var result struct {
		HookSpecificOutput struct {
			UpdatedMCPOutput []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"updatedMCPToolOutput"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	if len(result.HookSpecificOutput.UpdatedMCPOutput) == 0 {
		t.Fatal("updatedMCPToolOutput is empty")
	}
	return result.HookSpecificOutput.UpdatedMCPOutput[0].Text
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

// ── read ─────────────────────────────────────────────────────────────────────

func TestReadCompressionGoFile(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("package main\n\n")
	for i := 0; i < 100; i++ {
		fmt.Fprintf(&sb, "// This is a comment explaining line %d\n", i)
		fmt.Fprintf(&sb, "var v%d = %d\n\n", i, i)
	}
	raw := sb.String()

	modified, out := runHook(t, readPayload("main.go", raw))
	if !modified {
		t.Fatal("expected hook to modify Read output")
	}

	var result struct {
		HookSpecificOutput struct {
			UpdatedMCPOutput []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"updatedMCPToolOutput"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	compressed := result.HookSpecificOutput.UpdatedMCPOutput[0].Text
	reportGain(t, "read .go (100 commented vars)", raw, compressed)

	if strings.Contains(compressed, "// This is a comment") {
		t.Error("comment lines should have been stripped")
	}
	if !strings.Contains(compressed, "var v0") {
		t.Error("code lines should be preserved")
	}
}

func TestReadTruncation(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 400; i++ {
		fmt.Fprintf(&sb, "line %d: some content here\n", i)
	}
	raw := sb.String()

	modified, out := runHook(t, readPayload("data.txt", raw))
	if !modified {
		t.Fatal("400-line file should always be truncated regardless of language detection")
	}

	var result struct {
		HookSpecificOutput struct {
			UpdatedMCPOutput []struct {
				Text string `json:"text"`
			} `json:"updatedMCPToolOutput"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(result.HookSpecificOutput.UpdatedMCPOutput) == 0 {
		t.Fatal("expected updatedMCPToolOutput in hook response for truncated read")
	}
	compressed := result.HookSpecificOutput.UpdatedMCPOutput[0].Text
	reportGain(t, "read plain text (400 lines)", raw, compressed)

	if !strings.Contains(compressed, "not shown") {
		t.Error("expected truncation notice in output")
	}
}

// ── MCP ──────────────────────────────────────────────────────────────────────

func TestMCPCompression(t *testing.T) {
	raw := strings.Repeat("This is a long MCP tool response with lots of text. ", 100)

	modified, out := runHook(t, mcpPayload("mcp__myserver__query_data", raw))
	if !modified {
		t.Fatal("expected hook to modify large MCP output")
	}

	compressed := extractMCPOutput(t, out)
	reportGain(t, "mcp (5200 chars)", raw, compressed)

	if len(compressed) > 3100 {
		t.Errorf("expected MCP output truncated to ~3000 chars, got %d", len(compressed))
	}
	if !strings.Contains(compressed, "truncated") {
		t.Error("expected truncation notice in MCP output")
	}
}

func TestMCPSmallOutput(t *testing.T) {
	raw := `{"status": "ok"}`
	modified, _ := runHook(t, mcpPayload("mcp__myserver__ping", raw))
	if modified {
		t.Error("small MCP output should not be modified")
	}
}

// ── passthrough ───────────────────────────────────────────────────────────────

func TestMCPPassthrough(t *testing.T) {
	t.Setenv("PRUNESH_MCP_PASSTHROUGH_PATTERNS", "query_data*")
	raw := strings.Repeat("x", 5000)

	modified, _ := runHook(t, mcpPayload("mcp__myserver__query_data_large", raw))
	if modified {
		t.Error("tool matching passthrough pattern should not be compressed")
	}
}

func TestPostShellIsNoop(t *testing.T) {
	for _, agent := range []hook.Agent{hook.AgentClaudeCode, hook.AgentCursor, hook.AgentCodex, hook.AgentOpenCode} {
		for _, command := range []string{"git diff", "prunesh git diff", "git diff > result.txt"} {
			t.Run(string(agent)+"/"+command, func(t *testing.T) {
				modified, out := runHookAgent(t, bashPayload(command, strings.Repeat("changed line\n", 400)), agent)
				if modified || out != "" {
					t.Fatalf("shell output must only be filtered in the proxy: %q", out)
				}
			})
		}
	}
}
