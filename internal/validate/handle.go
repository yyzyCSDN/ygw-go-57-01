package validate

import "fmt"

// HandleStatus 描述句柄池的实时状态。
type HandleStatus struct {
	Open int
	Max  int
}

// Status 返回句柄池状态。
func (p *SessionPool) Status() HandleStatus {
	return HandleStatus{Open: p.OpenCount(), Max: p.MaxOpen()}
}

// Describe 返回句柄状态的展示文本。
func (s HandleStatus) Describe() string {
	return fmt.Sprintf("open=%d max=%d", s.Open, s.Max)
}
