package registry

import (
	"sort"

	"schemaregistry/internal/model"
)

// versionsOf 返回某个 schema 的全部版本副本。
func (r *Registry) versionsOf(name string) []model.Version {
	raw := r.versions[name]
	out := make([]model.Version, 0, len(raw))
	for _, version := range raw {
		out = append(out, *version)
	}
	return out
}

// registeredVersions 返回状态为 registered 的版本副本（升序）。
func (r *Registry) registeredVersions(name string) []model.Version {
	var out []model.Version
	for _, version := range r.versions[name] {
		if version.State == model.Registered {
			out = append(out, *version)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out
}

// latestRegistered 返回编号最大的已注册版本。
func (r *Registry) latestRegistered(name string) (model.Version, bool) {
	versions := r.registeredVersions(name)
	if len(versions) == 0 {
		return model.Version{}, false
	}
	return versions[len(versions)-1], true
}

// versionByNameNumber 返回指定编号的版本指针。
func (r *Registry) versionByNameNumber(name string, number int) (*model.Version, bool) {
	for _, version := range r.versions[name] {
		if version.Number == number {
			return version, true
		}
	}
	return nil, false
}

// markSuperseded 把编号小于 upToNumber 的已注册版本置为 superseded。
func (r *Registry) markSuperseded(name string, upToNumber int) {
	for _, version := range r.versions[name] {
		if version.State == model.Registered && version.Number < upToNumber {
			version.State = model.Superseded
		}
	}
}

// allNames 返回已知的全部 schema 名称。
func (r *Registry) allNames() []string {
	out := make([]string, 0, len(r.versions))
	for name := range r.versions {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func (r *Registry) now() int64 {
	return r.clock()
}
