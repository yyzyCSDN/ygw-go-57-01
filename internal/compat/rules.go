package compat

import (
	"fmt"

	"schemaregistry/internal/model"
)

// CheckPair 检查 base 与 candidate 两个版本在指定模式下的兼容性。
func CheckPair(base, candidate model.Version, mode model.CompatMode) (model.CompatResult, error) {
	if base.Name != candidate.Name {
		return model.CompatResult{}, fmt.Errorf("versions belong to different schemas: %s vs %s", base.Name, candidate.Name)
	}
	if base.Number == candidate.Number {
		return model.CompatResult{}, fmt.Errorf("cannot compare a version with itself: %d", base.Number)
	}
	result := model.CompatResult{
		BaseName:        base.Name,
		BaseNumber:      base.Number,
		CandidateNumber: candidate.Number,
		Mode:            mode,
		Compatible:      true,
	}
	var issues []string
	switch mode {
	case model.Backward:
		issues = backwardIssues(base, candidate)
	case model.Forward:
		issues = forwardIssues(base, candidate)
	case model.Full:
		issues = append(backwardIssues(base, candidate), forwardIssues(base, candidate)...)
	default:
		return model.CompatResult{}, fmt.Errorf("unknown compatibility mode %d", mode)
	}
	if len(issues) > 0 {
		result.Compatible = false
		result.Reason = issues[0]
	}
	return result, nil
}

// backwardIssues 返回 base 的必填字段在 candidate 中缺失的清单。
func backwardIssues(base, candidate model.Version) []string {
	var issues []string
	for _, field := range base.Fields {
		if !field.Required {
			continue
		}
		if _, ok := candidate.Field(field.Name); !ok {
			issues = append(issues, fmt.Sprintf("required field %q removed", field.Name))
		}
	}
	return issues
}

// forwardIssues 返回 candidate 的必填字段在 base 中缺失的清单。
func forwardIssues(base, candidate model.Version) []string {
	var issues []string
	for _, field := range candidate.Fields {
		if !field.Required {
			continue
		}
		if _, ok := base.Field(field.Name); !ok {
			issues = append(issues, fmt.Sprintf("new required field %q not present in base", field.Name))
		}
	}
	return issues
}
