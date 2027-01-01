package skills

import (
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

func TestSkillsForPresetMinimalRetainsJudgmentDay(t *testing.T) {
	skills := SkillsForPreset(model.PresetMinimal)
	if len(skills) != 1 || skills[0] != model.SkillJudgmentDay {
		t.Fatalf("SkillsForPreset(minimal) = %v, want judgment-day only", skills)
	}
}

func TestPresetAndPickerNeverOfferRetiredSDDSkills(t *testing.T) {
	for _, preset := range []model.PresetID{model.PresetMinimal, model.PresetEcosystemOnly, model.PresetFullGentleman, model.PresetCustom, "unknown"} {
		for _, id := range SkillsForPreset(preset) {
			if IsSDDSkill(id) {
				t.Errorf("preset %q offers retired skill %q", preset, id)
			}
		}
	}
	for _, id := range AllSkillIDs() {
		if IsSDDSkill(id) {
			t.Errorf("picker offers retired skill %q", id)
		}
	}
}

func TestSkillsForPresetEcosystemIncludesFrameworks(t *testing.T) {
	skills := SkillsForPreset(model.PresetEcosystemOnly)

	hasGoTesting := false
	hasSkillCreator := false
	for _, skill := range skills {
		if skill == model.SkillGoTesting {
			hasGoTesting = true
		}
		if skill == model.SkillCreator {
			hasSkillCreator = true
		}
	}

	if !hasGoTesting {
		t.Fatalf("ecosystem preset should include go-testing")
	}
	if !hasSkillCreator {
		t.Fatalf("ecosystem preset should include skill-creator")
	}
}

func TestSkillsForPresetFullIncludesAll(t *testing.T) {
	preset := SkillsForPreset(model.PresetFullGentleman)
	all := AllSkillIDs()

	presetSet := make(map[model.SkillID]bool, len(preset))
	for _, id := range preset {
		presetSet[id] = true
	}

	for _, id := range all {
		if !presetSet[id] {
			t.Fatalf("selectable inventory skill %q is missing from the full preset", id)
		}
	}
}

func TestSkillsForPresetIncludesWorkflowSkills(t *testing.T) {
	required := []model.SkillID{
		model.SkillChainedPR,
		model.SkillSkillRegistry,
		model.SkillWorkUnitCommits,
		model.SkillCognitiveDoc,
		model.SkillBranchPR,
		model.SkillIssueCreation,
		model.SkillSystemicIssueTriage,
		model.SkillRDDDefectWorkflow,
		model.SkillGentleAIBench,
		model.SkillCommentWriter,
	}
	for _, preset := range []model.PresetID{model.PresetFullGentleman, model.PresetEcosystemOnly, "", "unknown"} {
		t.Run(string(preset), func(t *testing.T) {
			present := make(map[model.SkillID]bool)
			for _, skill := range SkillsForPreset(preset) {
				present[skill] = true
			}
			for _, skill := range required {
				if !present[skill] {
					t.Errorf("SkillsForPreset(%q) missing workflow skill %q", preset, skill)
				}
			}
		})
	}
}

func TestSkillsForPresetCustomReturnsNil(t *testing.T) {
	skills := SkillsForPreset(model.PresetCustom)
	if skills != nil {
		t.Fatalf("custom preset should return nil, got %v", skills)
	}
}

func TestAllSkillIDsIncludesEveryKnownSkill(t *testing.T) {
	all := AllSkillIDs()

	required := []model.SkillID{
		model.SkillCreator,
		model.SkillSkillRegistry,
		model.SkillCognitiveDoc,
		model.SkillCommentWriter,
		model.SkillJudgmentDay,
		model.SkillImprover,
		model.SkillGoTesting,
		model.SkillSystemicIssueTriage,
		model.SkillGentleAIBench,
	}

	skillSet := make(map[model.SkillID]struct{}, len(all))
	for _, skill := range all {
		skillSet[skill] = struct{}{}
	}

	for _, req := range required {
		if _, ok := skillSet[req]; !ok {
			t.Fatalf("AllSkillIDs() missing %q", req)
		}
	}
}

func TestRequestedBundledSkillsAreInPresetSkillSets(t *testing.T) {
	required := []model.SkillID{
		model.SkillCreator,
		model.SkillSkillRegistry,
		model.SkillCognitiveDoc,
		model.SkillJudgmentDay,
		model.SkillWorkUnitCommits,
		model.SkillImprover,
	}

	for _, preset := range []model.PresetID{model.PresetEcosystemOnly, model.PresetFullGentleman} {
		t.Run(string(preset), func(t *testing.T) {
			skillSet := make(map[model.SkillID]struct{})
			for _, skill := range SkillsForPreset(preset) {
				skillSet[skill] = struct{}{}
			}

			for _, req := range required {
				if _, ok := skillSet[req]; !ok {
					t.Fatalf("SkillsForPreset(%q) missing requested bundled skill %q", preset, req)
				}
			}
		})
	}
}
