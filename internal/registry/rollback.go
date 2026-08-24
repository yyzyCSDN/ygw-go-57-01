package registry

import (
	"fmt"

	"schemaregistry/internal/model"
)

// Rollback 把 schema 的当前版本回滚到指定版本；target 为 0 表示整体注销。
func (r *Registry) Rollback(name string, target int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	latest, ok := r.latestRegistered(name)
	if !ok {
		return ErrNotRegistered
	}
	now := r.now()
	if target == 0 {
		for _, version := range r.versions[name] {
			if version.State == model.Registered || version.State == model.Superseded {
				version.State = model.RolledBack
			}
		}
		r.compat.ResetBaseline(name)
		r.compatCache.Invalidate(name)
		if err := r.resolver.UpdateOnRollback(name, latest.Number, 0); err != nil {
			return err
		}
		r.notifier.Publish(model.Event{Kind: model.EventRolledBack, Schema: name, Version: latest.Number, At: now})
		r.notifier.Publish(model.Event{Kind: model.EventRefUpdated, Schema: name, Version: 0, At: now})
		return nil
	}
	targetVersion, ok := r.versionByNameNumber(name, target)
	if !ok || targetVersion.State == model.Draft || targetVersion.State == model.RolledBack {
		return fmt.Errorf("version %s@%d is not eligible for rollback", name, target)
	}
	if latest.Number == target {
		return nil
	}
	latest.State = model.RolledBack
	targetVersion.State = model.Registered
	r.compat.ResetBaseline(name)
	r.compatCache.Invalidate(name)
	if err := r.resolver.UpdateOnRollback(name, latest.Number, target); err != nil {
		return err
	}
	r.notifier.Publish(model.Event{Kind: model.EventRolledBack, Schema: name, Version: target, At: now})
	r.notifier.Publish(model.Event{Kind: model.EventRefUpdated, Schema: name, Version: 0, At: now})
	return nil
}
