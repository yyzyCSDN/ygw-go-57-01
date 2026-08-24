package ref

import "schemaregistry/internal/model"

// ResolveTarget 按当前注册状态解析单个引用目标。
func (r *Resolver) ResolveTarget(refName string, refVersion int) (model.RefTarget, error) {
	return r.resolveOne(refName, refVersion)
}

// FindTarget 在目标列表中查找指定 schema 的引用。
func FindTarget(targets []model.RefTarget, name string) (model.RefTarget, bool) {
	for _, target := range targets {
		if target.Name == name {
			return target, true
		}
	}
	return model.RefTarget{}, false
}
