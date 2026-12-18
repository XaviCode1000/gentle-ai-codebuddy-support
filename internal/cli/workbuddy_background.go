package cli

import (
	"fmt"
	"os"
	"strings"
)

// WorkBuddyBackgroundSubagentsEnv carries the managed WorkBuddy background
// policy intent when the flag is absent.
const WorkBuddyBackgroundSubagentsEnv = "GENTLE_AI_WORKBUDDY_BACKGROUND_SUBAGENTS"

// LegacyCodeBuddyBackgroundSubagentsEnv is the pre-rename environment variable.
// It is still honored when the canonical variable is unset.
const LegacyCodeBuddyBackgroundSubagentsEnv = "GENTLE_AI_CODEBUDDY_BACKGROUND_SUBAGENTS"

// resolveWorkBuddyBackgroundCLI resolves the managed background policy intent
// for WorkBuddy. CLI outranks the environment. A nil result means no decision
// was expressed, so the managed block is left untouched instead of being
// removed by a sync that never asked about it.
func firstNonEmptyEnv(names ...string) string {
	for _, name := range names {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return ""
}

func resolveWorkBuddyBackgroundCLI(set bool, raw string) (*bool, error) {
	value, source := strings.TrimSpace(raw), "flag"
	if !set {
		value, source = firstNonEmptyEnv(WorkBuddyBackgroundSubagentsEnv, LegacyCodeBuddyBackgroundSubagentsEnv), "environment"
	}
	switch strings.ToLower(value) {
	case "":
		return nil, nil
	case "on":
		enabled := true
		return &enabled, nil
	case "off":
		enabled := false
		return &enabled, nil
	default:
		// refusal:by-design human-authority: invalid flag/env value is a usage error whose only honest continuation is the operator correcting their input; no gentle-ai command can auto-resolve a mistyped intent.
		return nil, fmt.Errorf("invalid %s value %q: use on or off", source, value)
	}
}
