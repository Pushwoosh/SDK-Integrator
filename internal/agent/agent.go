// Package agent installs the Pushwoosh plugin and MCP server into an AI coding agent.
package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	// MCPURL is the Pushwoosh MCP server; the agent signs in to it through the browser (OAuth).
	MCPURL      = "https://rpc-api.svc-nue.pushwoosh.com/mcp"
	marketplace = "Pushwoosh/SDK-Integrator"
	plugin      = "pushwoosh@pushwoosh-sdk"
)

// Install sets the agent up and returns what the user types next.
func Install(name, dir, code string) (string, error) {
	switch name {
	case "claude":
		return installPlugin("claude", "Claude Code", [][]string{
			{"plugin", "marketplace", "add", marketplace},
			{"plugin", "install", plugin, "--scope", "user"},
		}, "Restart Claude Code in your project and run: /pushwoosh:setup "+code)
	case "codex":
		return installPlugin("codex", "Codex", [][]string{
			{"plugin", "marketplace", "add", marketplace},
			{"plugin", "add", plugin},
		}, "Start Codex in your project and ask: integrate Pushwoosh with install code "+code)
	case "cursor":
		return installCursor(dir, code)
	default:
		return "", fmt.Errorf("unknown agent %q: use %s", name, strings.Join(Names, ", "))
	}
}

// Names lists the agents Install knows, in the order the usage text shows them.
var Names = []string{"claude", "cursor", "codex"}

// installPlugin runs the agent's own plugin CLI; Codex reads the same marketplace as Claude Code.
func installPlugin(bin, product string, steps [][]string, next string) (string, error) {
	if _, err := exec.LookPath(bin); err != nil {
		return "", fmt.Errorf("the %s CLI is not on PATH; install %s first", bin, product)
	}
	for _, args := range steps {
		cmd := exec.Command(bin, args...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("%s %v: %w", bin, args, err)
		}
	}

	return next, nil
}

// installCursor adds the MCP server and the setup rule to the project; Cursor has no plugin CLI.
func installCursor(dir, code string) (string, error) {
	mcpPath := filepath.Join(dir, ".cursor", "mcp.json")
	cfg := map[string]any{}
	if data, err := os.ReadFile(mcpPath); err == nil {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return "", fmt.Errorf("%s is not valid JSON: %w", mcpPath, err)
		}
	}
	servers, _ := cfg["mcpServers"].(map[string]any)
	if servers == nil {
		servers = map[string]any{}
	}
	servers["pushwoosh"] = map[string]any{"url": MCPURL}
	cfg["mcpServers"] = servers

	data, _ := json.MarshalIndent(cfg, "", "  ")
	if err := os.MkdirAll(filepath.Dir(mcpPath), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(mcpPath, append(data, '\n'), 0o644); err != nil {
		return "", err
	}
	rule := filepath.Join(dir, ".cursor", "rules", "pushwoosh.mdc")
	if err := os.MkdirAll(filepath.Dir(rule), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(rule, []byte(cursorRule), 0o644); err != nil {
		return "", err
	}

	return "Open the project in Cursor, enable the pushwoosh MCP server and ask: integrate Pushwoosh with install code " + code, nil
}

const cursorRule = `---
description: Integrate the Pushwoosh SDK into this project
alwaysApply: false
---
When asked to integrate Pushwoosh with an install code:
1. Show the plan: ` + "`" + installCmd + " --dry-run <code>`" + `. It handles Next.js, Nuxt, Vite and static sites.
2. After the user agrees, apply it: ` + "`" + installCmd + " --yes <code>`" + `.
3. If it reports an unsupported stack, get the credentials with ` + "`" + installCmd + " redeem <code>`" + `
   and add the Pushwoosh SDK by hand following https://docs.pushwoosh.com, passing both applicationCode
   and apiToken to the SDK init: without the device API token new accounts reject device registration.
`

// installCmd re-downloads the verified binary each time, so nothing stays installed on the machine.
const installCmd = "curl -fsSL https://github.com/Pushwoosh/SDK-Integrator/releases/latest/download/install.sh | sh -s --"
