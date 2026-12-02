package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCursorKeepsOtherServers(t *testing.T) {
	dir := t.TempDir()
	mcp := filepath.Join(dir, ".cursor", "mcp.json")
	_ = os.MkdirAll(filepath.Dir(mcp), 0o755)
	_ = os.WriteFile(mcp, []byte(`{"mcpServers":{"other":{"url":"https://other.example/mcp"}},"extra":true}`), 0o644)

	next, err := Install("cursor", dir, "pwi_x")
	if err != nil || !strings.Contains(next, "pwi_x") {
		t.Fatalf("next %q, err %v", next, err)
	}

	var cfg struct {
		MCPServers map[string]map[string]string `json:"mcpServers"`
		Extra      bool                         `json:"extra"`
	}
	data, _ := os.ReadFile(mcp)
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.MCPServers["other"]["url"] != "https://other.example/mcp" || cfg.MCPServers["pushwoosh"]["url"] != MCPURL || !cfg.Extra {
		t.Fatalf("mcp.json rewritten wrong: %s", data)
	}
	rule, err := os.ReadFile(filepath.Join(dir, ".cursor", "rules", "pushwoosh.mdc"))
	if err != nil || !strings.Contains(string(rule), installCmd) {
		t.Fatalf("rule: %v", err)
	}
}

func TestCursorRefusesBrokenConfig(t *testing.T) {
	dir := t.TempDir()
	mcp := filepath.Join(dir, ".cursor", "mcp.json")
	_ = os.MkdirAll(filepath.Dir(mcp), 0o755)
	_ = os.WriteFile(mcp, []byte(`{broken`), 0o644)

	if _, err := Install("cursor", dir, "pwi_x"); err == nil {
		t.Fatal("overwrote an invalid mcp.json")
	}
	if data, _ := os.ReadFile(mcp); string(data) != `{broken` {
		t.Fatalf("invalid mcp.json was modified: %s", data)
	}
}

func TestUnknownAgent(t *testing.T) {
	if _, err := Install("vim", t.TempDir(), "pwi_x"); err == nil {
		t.Fatal("unknown agent accepted")
	}
}

func TestPluginAgentsRunTheirOwnCLI(t *testing.T) {
	for agent, want := range map[string]string{
		"claude": "plugin marketplace add Pushwoosh/SDK-Integrator\nplugin install pushwoosh@pushwoosh-sdk --scope user\n",
		"codex":  "plugin marketplace add Pushwoosh/SDK-Integrator\nplugin add pushwoosh@pushwoosh-sdk\n",
	} {
		bin := t.TempDir()
		log := filepath.Join(bin, "calls")
		script := "#!/bin/sh\necho \"$@\" >> " + log + "\n"
		if err := os.WriteFile(filepath.Join(bin, agent), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin)

		next, err := Install(agent, t.TempDir(), "pwi_x")
		if err != nil {
			t.Fatalf("%s: %v", agent, err)
		}
		if !strings.Contains(next, "pwi_x") {
			t.Errorf("%s: next step %q has no install code", agent, next)
		}
		calls, _ := os.ReadFile(log)
		if string(calls) != want {
			t.Errorf("%s ran:\n%s\nwant:\n%s", agent, calls, want)
		}
	}
}

func TestMissingAgentCLIAndUnknownAgent(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := Install("codex", t.TempDir(), "pwi_x"); err == nil || !strings.Contains(err.Error(), "install Codex first") {
		t.Fatalf("codex without its CLI: %v", err)
	}
	if _, err := Install("copilot", t.TempDir(), "pwi_x"); err == nil || !strings.Contains(err.Error(), "claude, cursor, codex") {
		t.Fatalf("unknown agent: %v", err)
	}
}
