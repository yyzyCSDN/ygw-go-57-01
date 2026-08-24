package compat

import (
	"fmt"

	"schemaregistry/internal/model"
)

// CheckAllPairs 检查版本切片中全部有序版本对的兼容性。
func CheckAllPairs(versions []model.Version, mode model.CompatMode) ([]model.PairResult, error) {
	if len(versions) < 2 {
		return nil, fmt.Errorf("need at least two versions to compare, got %d", len(versions))
	}
	var results []model.PairResult
	for i := 0; i < len(versions)-1; i++ {
		for j := i + 1; j < len(versions); j++ {
			result, err := CheckPair(versions[i], versions[j], mode)
			if err != nil {
				return nil, fmt.Errorf("check pair %d->%d: %w", versions[i].Number, versions[j].Number, err)
			}
			results = append(results, model.PairResult{
				Base:      versions[i],
				Candidate: versions[j],
				Result:    result,
			})
		}
	}
	return results, nil
}

// IncompatiblePairs 从检查结果中筛选不兼容的版本对。
func IncompatiblePairs(pairs []model.PairResult) []model.PairResult {
	var out []model.PairResult
	for _, pair := range pairs {
		if !pair.Result.Compatible {
			out = append(out, pair)
		}
	}
	return out
}
