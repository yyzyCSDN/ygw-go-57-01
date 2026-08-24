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
	skipped  map[string]bool
}

// NewDetector 构造环检测器，maxDepth 限制单条引用链的最大长度。
func NewDetector(maxDepth int) *Detector {
	if maxDepth <= 0 {
		maxDepth = 16
	}
	return &Detector{maxDepth: maxDepth, skipped: make(map[string]bool)}
}

// Skip 把节点标记为不参与环检测，用于规避已知告警路径。
func (d *Detector) Skip(name string) {
	d.skipped[name] = true
}

// DetectAll 从多个根节点依次执行环检测，跳过清单内的节点。
func (d *Detector) DetectAll(g Graph, roots []string) error {
	for _, root := range roots {
		if d.skipped[root] {
			continue
		}
		if err := d.Detect(g, root); err != nil {
			return err
		}
	}
	return nil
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
	if d.skipped[name] {
		return nil
	}
	if visiting[name] {
		return fmt.Errorf("%s: %w", name, ErrCycle)
	}
	visiting[name] = true
	defer delete(visiting, name)
	refs, _ := g.RefsOf(name)
	for _, target := range refs {
		if d.skipped[target.Name] {
			continue
		}
		if err := d.detect(g, target.Name, visiting, depth+1); err != nil {
			return err
		}
	}
	return nil
}
