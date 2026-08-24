package ref

import (
	"fmt"

	"schemaregistry/internal/model"
)

// Reindex 用新版本的解析结果更新引用索引，并在写入前做环检测；
// 引用解析失败或存在引用环时返回错误，调用方应据此中止注册。
func (r *Resolver) Reindex(name string, version model.Version) error {
	targets, err := r.Resolve(name, version)
	if err != nil {
		return fmt.Errorf("reindex %s@%d: %w", name, version.Number, err)
	}
	graph := &mergeGraph{base: r, selfName: name, selfRefs: targets}
	if err := r.detector.Detect(graph, name); err != nil {
		return fmt.Errorf("cycle check %s@%d: %w", name, version.Number, err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	entries := make(map[string]refEntry, len(targets))
	for _, target := range targets {
		entries[target.Name] = refEntry{target: target, state: model.Active}
		refs := r.referrers[target.Name]
		if refs == nil {
			refs = make(map[string]bool)
		}
		refs[name] = true
		r.referrers[target.Name] = refs
	}
	r.index[name] = entries
	return nil
}

// TargetsFor 返回某个 schema 当前解析到的引用目标。
func (r *Resolver) TargetsFor(name string) []model.RefTarget {
	r.mu.RLock()
	defer r.mu.RUnlock()
	entries := r.index[name]
	out := make([]model.RefTarget, 0, len(entries))
	for _, entry := range entries {
		out = append(out, entry.target)
	}
	return out
}

// RefStateOf 返回某条引用的节点状态。
func (r *Resolver) RefStateOf(schema, refName string) (model.RefState, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	entry, ok := r.index[schema][refName]
	return entry.state, ok
}

// ReferencedBy 返回引用了指定 schema 的全部 schema 名称。
func (r *Resolver) ReferencedBy(name string) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	refs := r.referrers[name]
	out := make([]string, 0, len(refs))
	for refName := range refs {
		out = append(out, refName)
	}
	return out
}

// RefsOf 实现 cycle.Graph：返回 schema 的索引引用；未知 schema 返回错误。
func (r *Resolver) RefsOf(name string) ([]model.RefTarget, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if entries, ok := r.index[name]; ok {
		var out []model.RefTarget
		for _, entry := range entries {
			if entry.state != model.Removed {
				out = append(out, entry.target)
			}
		}
		return out, nil
	}
	if r.source.IsRegistered(name) {
		return nil, nil
	}
	return nil, ErrUnknownSchema
}

// mergeGraph 把正在注册的版本引用并入既有索引视图。
type mergeGraph struct {
	base     *Resolver
	selfName string
	selfRefs []model.RefTarget
}

func (g *mergeGraph) RefsOf(name string) ([]model.RefTarget, error) {
	if name == g.selfName {
		return append([]model.RefTarget(nil), g.selfRefs...), nil
	}
	return g.base.RefsOf(name)
}
