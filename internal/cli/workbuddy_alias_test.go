package cli

import (
	"reflect"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
	"github.com/gentleman-programming/gentle-ai/v5/internal/system"
)

func TestAsAgentIDsNormalizesLegacyCodeBuddyAlias(t *testing.T) {
	for _, input := range []string{"workbuddy", "codebuddy"} {
		t.Run(input, func(t *testing.T) {
			got, err := asAgentIDs([]string{input})
			if err != nil {
				t.Fatalf("asAgentIDs(%q) error = %v", input, err)
			}
			want := []model.AgentID{model.AgentWorkBuddy}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("asAgentIDs(%q) = %v, want %v", input, got, want)
			}
		})
	}
}

func TestDefaultAgentsFromDetectionNormalizesLegacyCodeBuddyAlias(t *testing.T) {
	detection := system.DetectionResult{Configs: []system.ConfigState{{Agent: "codebuddy", Exists: true}}}
	got := defaultAgentsFromDetection(detection)
	want := []model.AgentID{model.AgentWorkBuddy}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("defaultAgentsFromDetection(legacy codebuddy) = %v, want %v", got, want)
	}
}
