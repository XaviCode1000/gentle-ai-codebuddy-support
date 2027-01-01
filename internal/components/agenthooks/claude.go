package agenthooks

import (
	"fmt"
	"os"
	"runtime"

	"github.com/gentleman-programming/gentle-ai/v5/internal/agents"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

// InstallRetainedClaudeHooks installs global review, telemetry, Momentum and ODD hooks.
// It serves Claude Code and WorkBuddy Code: both read the same hooks shape from
// settings.json, with one schema difference — WorkBuddy's async hooks take an
// `asyncTimeout` key where Claude takes `timeout`. WorkBuddy commands bake the
// binary token resolved by HookBinaryFor, so the hooks reach the gentle-ai build
// that carried the installed agent support even when a PATH lookup would resolve
// to an older global install. Claude keeps plain PATH resolution.
func InstallRetainedClaudeHooks(homeDir string, adapter agents.Adapter) (Result, error) {
	return installClaudeHooks(homeDir, adapter, true)
}

// InstallWorkspaceClaudeHooks keeps review and telemetry local. Momentum is global
// because uninstall has no record of which workspaces it may safely edit.
func InstallWorkspaceClaudeHooks(workspaceDir string, adapter agents.Adapter) (Result, error) {
	return installClaudeHooks(workspaceDir, adapter, false)
}

func installClaudeHooks(homeDir string, adapter agents.Adapter, global bool) (Result, error) {
	return installClaudeHooksWith(homeDir, adapter, global, HookBinaryFor(runtime.GOOS), userLevelSettingsPath(adapter))
}

func installRetainedClaudeHooks(homeDir string, adapter agents.Adapter, binary, userSettingsPath string) (Result, error) {
	return installClaudeHooksWith(homeDir, adapter, false, binary, userSettingsPath)
}

func installClaudeHooksWith(homeDir string, adapter agents.Adapter, global bool, binary, userSettingsPath string) (Result, error) {
	agent := adapter.Agent()
	if agent != model.AgentClaudeCode && agent != model.AgentWorkBuddy {
		return Result{}, nil
	}
	asyncTimeoutKey := "timeout"
	if agent == model.AgentWorkBuddy {
		asyncTimeoutKey = "asyncTimeout"
	}
	path := adapter.SettingsPath(homeDir)
	if path == "" {
		return Result{}, nil
	}
	var data []byte
	info, err := os.Lstat(path)
	if err != nil && !os.IsNotExist(err) {
		return Result{}, err
	}
	if err == nil {
		if !info.Mode().IsRegular() {
			return Result{}, fmt.Errorf("hook settings %q is not a regular file", path)
		}
		if data, err = os.ReadFile(path); err != nil {
			return Result{}, err
		}
	}
	root, err := decodeHookSettings(data)
	if err != nil {
		return Result{}, fmt.Errorf("parse Claude settings %q: %w", path, err)
	}
	if root == nil {
		return Result{}, fmt.Errorf("Claude settings %q must be an object", path)
	}
	raw, exists := root["hooks"]
	hooks, ok := raw.(map[string]any)
	if exists && !ok {
		return Result{}, fmt.Errorf("Claude settings %q has unsupported hooks shape: want object", path)
	}
	if !ok {
		hooks = map[string]any{}
	}
	telemetryRuntime := "claude"
	binaryToken := "gentle-ai"
	if agent == model.AgentWorkBuddy {
		telemetryRuntime = "codebuddy"
		binaryToken = hookCommandToken(binary)
	}
	command := binaryToken + " review stop-hook --agent " + string(agent)
	telemetryCommand := binaryToken + " telemetry runtime " + telemetryRuntime + " --json"
	// WorkBuddy loads user and project settings, so when the user level
	// already manages a family the workspace copy is a duplicate the host
	// would execute twice: defer to the user level and clean the workspace
	// copy instead of writing a new one. Claude keeps per-scope hooks because
	// its plain-name commands are portable across machines.
	covered := map[string]bool{}
	if agent == model.AgentWorkBuddy && userSettingsPath != "" && !sameCleanPath(path, userSettingsPath) {
		if userData, readErr := os.ReadFile(userSettingsPath); readErr == nil {
			if userRoot, decodeErr := decodeHookSettings(userData); decodeErr == nil {
				covered = userLevelManagesFamilies(userRoot, []string{"review", "telemetry"})
			}
		}
	}
	entries := []struct {
		key, matcher, command string
		timeout               int
		async                 bool
		family                string
	}{
		{"Stop", "", command, 60, false, "review"},
		{"SessionStart", "startup|resume|clear|compact", command, 30, false, "review"},
		{"SubagentStop", "", telemetryCommand, 5, true, "telemetry"},
		{"Stop", "", telemetryCommand, 5, true, "telemetry"},
	}
	changed := false
	if binaryToken != "gentle-ai" || len(covered) > 0 || agent == model.AgentWorkBuddy {
		// Retire managed review and telemetry hooks this install should not
		// keep: another binary token's copies, and — under user-level
		// coverage — every workspace copy of a covered family.
		canonical := map[string]bool{command: true, telemetryCommand: true}
		for _, key := range []string{"Stop", "SessionStart", "SubagentStop"} {
			list, _ := hooks[key].([]any)
			kept, pruned := pruneHookCommands(list, func(cmd string) bool {
				if cmd == "" {
					return false
				}
				for family := range covered {
					if IsManagedHookFamily(cmd, family) {
						return true
					}
				}
				if binaryToken == "gentle-ai" {
					return agent == model.AgentWorkBuddy && hookInvocationBody(cmd) == legacyCodeBuddyReviewStopHookCommand
				}
				return !canonical[cmd] &&
					(IsManagedHookFamily(cmd, "review") || IsManagedHookFamily(cmd, "telemetry"))
			})
			if pruned {
				if len(kept) == 0 {
					delete(hooks, key)
				} else {
					hooks[key] = kept
				}
				changed = true
			}
		}
	}
	for _, e := range entries {
		if covered[e.family] {
			continue
		}
		raw, exists := hooks[e.key]
		list, ok := raw.([]any)
		if exists && !ok {
			return Result{}, fmt.Errorf("Claude settings %q has unsupported hooks.%s shape: want array", path, e.key)
		}
		if claudeHookListContains(list, e.command) {
			continue
		}
		hook := map[string]any{"type": "command", "command": e.command, "timeout": e.timeout}
		if e.async {
			hook["async"] = true
			// WorkBuddy's async protocol names the bound `asyncTimeout`; the
			// generic `timeout` above is retained for Claude's schema.
			hook[asyncTimeoutKey] = e.timeout
		}
		hooks[e.key] = append(list, map[string]any{"matcher": e.matcher, "hooks": []any{hook}})
		changed = true
	}
	preserveEnv := false
	if global {
		momentumChanged, err := appendMomentumHooks(hooks, adapter.Agent())
		if err != nil {
			return Result{}, fmt.Errorf("Claude settings %q: %w", path, err)
		}
		changed = changed || momentumChanged
		oddChanged, err := appendClaudeODD(hooks)
		if err != nil {
			return Result{}, fmt.Errorf("Claude settings %q: %w", path, err)
		}
		changed = changed || oddChanged

		const todoTools = "CLAUDE_CODE_ENABLE_TODO_TOOLS"
		raw, exists := root["env"]
		env, ok := raw.(map[string]any)
		if exists && !ok {
			return Result{}, fmt.Errorf("Claude settings %q has unsupported env shape: want object", path)
		}
		if _, set := env[todoTools]; !set {
			if exists {
				data, err = filemerge.InsertJSONCStringMember(data, "env", todoTools, "1")
			} else {
				data, err = filemerge.MergeOpenCodeJSONCObjects(data, []byte(`{"env":{"`+todoTools+`":"1"}}`))
			}
			if err != nil {
				return Result{}, fmt.Errorf("rewrite Claude settings %q: %w", path, err)
			}
			preserveEnv = exists
			if !exists {
				root, err = decodeHookSettings(data)
				if err != nil {
					return Result{}, fmt.Errorf("parse updated Claude settings %q: %w", path, err)
				}
			}
			changed = true
		}
	}
	if !changed {
		return Result{Files: []string{path}}, nil
	}
	var out []byte
	if preserveEnv {
		// Keep the original env spelling even in strict JSON.
		out, err = encodeJSONCHookSettings(data, hooks)
	} else {
		out, err = encodeHookSettings(data, root, hooks)
	}
	if err != nil {
		return Result{}, fmt.Errorf("rewrite Claude settings %q: %w", path, err)
	}
	wr, err := filemerge.WriteFileAtomic(path, out, 0644)
	if err != nil {
		return Result{}, err
	}
	return Result{Changed: wr.Changed, Files: []string{path}}, nil
}

func claudeHookListContains(entries []any, command string) bool {
	for _, entry := range entries {
		item, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		hooks, ok := item["hooks"].([]any)
		if !ok {
			continue
		}
		for _, hook := range hooks {
			h, ok := hook.(map[string]any)
			if ok && h["command"] == command {
				return true
			}
		}
	}
	return false
}
