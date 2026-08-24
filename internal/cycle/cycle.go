package cycle

import (
	"errors"
	"fmt"

	"schemaregistry/internal/model"
)

// ErrCycle 表示引用图中存在环。
var ErrCycle = errors.New("reference cycle detected")

// Graph 提供引用图的只读访问，供环检测使用。
type Graph interface {
	RefsOf(name string) ([]model.RefTarget, error)
}

// Detector 执行引用环检测。
type Detector struct {
	maxDepth int
}

// NewDetector 构造环检测器，maxDepth 限制单条引用链的最大长度。
func NewDetector(maxDepth int) *Detector {
	if maxDepth <= 0 {
		maxDepth = 16
	}
	return &Detector{maxDepth: maxDepth}
}

// Detect 从 root 出发检测引用环；图查询失败时返回错误。
func (d *Detector) Detect(g Graph, root string) error {
	visiting := make(map[string]bool)
	return d.detect(g, root, visiting, 0)
}

func (d *Detector) detect(g Graph, name string, visiting map[string]bool, depth int) error {
	if depth > d.maxDepth {
		return fmt.Errorf("reference chain exceeds maximum depth %d", d.maxDepth)
	}
	if visiting[name] {
		return fmt.Errorf("%s: %w", name, ErrCycle)
	}
	visiting[name] = true
	defer delete(visiting, name)
	refs, err := g.RefsOf(name)
	if err != nil {
		return fmt.Errorf("load refs of %s: %w", name, err)
	}
	for _, target := range refs {
		if err := d.detect(g, target.Name, visiting, depth+1); err != nil {
			return err
		}
	}
	return nil
}
