package skills

import "github.com/gentleman-programming/gentle-ai/v5/internal/model"

// Retained orchestration skill installed by every non-custom preset.
var orchestrationSkills = []model.SkillID{model.SkillJudgmentDay}

// selectableFoundationSkills is the canonical display order of the retained
// general skills. The fork installs the full inventory by default so workflow
// skills are available in every project.
var selectableFoundationSkills = []model.SkillID{
	model.SkillGoTesting,
	model.SkillGentleAIBench,
	model.SkillCreator,
	model.SkillImprover,
	model.SkillBranchPR,
	model.SkillIssueCreation,
	model.SkillSkillRegistry,
	model.SkillChainedPR,
	model.SkillCognitiveDoc,
	model.SkillCommentWriter,
	model.SkillWorkUnitCommits,
	model.SkillRDDDefectWorkflow,
	model.SkillSystemicIssueTriage,
}

var foundationSkills = selectableFoundationSkills

// SkillsForPreset returns retained skills for a preset. Custom has no defaults;
// unknown presets use the full product inventory.
func SkillsForPreset(preset model.PresetID) []model.SkillID {
	switch preset {
	case model.PresetMinimal:
		return copySkills(orchestrationSkills)
	case model.PresetCustom:
		return nil
	default:
		all := copySkills(orchestrationSkills)
		return append(all, foundationSkills...)
	}
}

// AllSkillIDs returns every selectable retained skill, including contributors.
func AllSkillIDs() []model.SkillID {
	all := copySkills(orchestrationSkills)
	return append(all, selectableFoundationSkills...)
}

func copySkills(src []model.SkillID) []model.SkillID {
	dst := make([]model.SkillID, len(src))
	copy(dst, src)
	return dst
}
