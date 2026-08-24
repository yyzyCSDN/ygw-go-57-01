package ref

import "schemaregistry/internal/model"

// UpdateOnRollback 在版本回滚后把引用目标迁移到新版本；newNumber 为 0 表示注销。
func (r *Resolver) UpdateOnRollback(name string, oldNumber, newNumber int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if newNumber <= 0 {
		for refName, entries := range r.index {
			for refSchema, entry := range entries {
				if entry.target.Name == name {
					entry.state = model.Removed
					entries[refSchema] = entry
				}
			}
			r.index[refName] = entries
		}
		return nil
	}
	for refName, entries := range r.index {
		changed := false
		for refSchema, entry := range entries {
			if entry.target.Name == name && entry.target.Version == oldNumber {
				entry.state = model.Updating
				entry.target.Version = newNumber
				entry.state = model.Active
				entries[refSchema] = entry
				changed = true
			}
		}
		if changed {
			r.index[refName] = entries
		}
	}
	return nil
}
