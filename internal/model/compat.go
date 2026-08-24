package model

import "fmt"

// CompatMode 表示兼容性检查的模式。
type CompatMode int

const (
	Backward CompatMode = iota
	Forward
	Full
)

// String 返回兼容性模式的展示文本。
func (m CompatMode) String() string {
	switch m {
	case Backward:
		return "backward"
	case Forward:
		return "forward"
	case Full:
		return "full"
	default:
		return "unknown"
	}
}

// BothWays 判断该模式是否要求双向检查。
func (m CompatMode) BothWays() bool {
	return m == Full
}

// CompatResult 表示一次兼容性检查的结论。
type CompatResult struct {
	Compatible      bool
	BaseName        string
	BaseNumber      int
	CandidateNumber int
	Mode            CompatMode
	Reason          string
}

// Describe 返回兼容性结论的展示文本。
func (r CompatResult) Describe() string {
	verdict := "compatible"
	if !r.Compatible {
		verdict = "incompatible"
	}
	return fmt.Sprintf("%s@%d vs %s@%d (%s): %s",
		r.BaseName, r.BaseNumber, r.BaseName, r.CandidateNumber, r.Mode, verdict)
}

// PairResult 表示版本对之间的兼容性检查结果。
type PairResult struct {
	Base      Version
	Candidate Version
	Result    CompatResult
}

// Describe 返回版本对检查结果的展示文本。
func (p PairResult) Describe() string {
	return fmt.Sprintf("%d -> %d: %s", p.Base.Number, p.Candidate.Number, p.Result.Describe())
}
