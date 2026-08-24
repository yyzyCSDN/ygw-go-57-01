package registry

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"schemaregistry/internal/cache"
	"schemaregistry/internal/compat"
	"schemaregistry/internal/model"
	"schemaregistry/internal/notify"
	"schemaregistry/internal/ref"
	"schemaregistry/internal/validate"
)

// ErrNotRegistered 表示 schema 尚未注册任何版本。
var ErrNotRegistered = errors.New("schema has no registered version")

// Registry 是 schema 注册中心，串联版本登记、兼容性检查、引用解析、缓存与通知。
type Registry struct {
	mu           sync.Mutex
	versions     map[string][]*model.Version
	compat       *compat.Checker
	resolver     *ref.Resolver
	compatCache  *cache.CompatCache
	validateCache *cache.ValidateCache
	validator    *validate.Validator
	notifier     *notify.Notifier
	clock        func() int64
}

// New 构造注册中心，内部装配全部组件。
func New(clock func() int64) *Registry {
	if clock == nil {
		clock = func() int64 { return time.Now().Unix() }
	}
	r := &Registry{
		versions:      make(map[string][]*model.Version),
		compatCache:   cache.NewCompatCache(),
		validateCache: cache.NewValidateCache(),
		notifier:      notify.NewNotifier(),
		clock:         clock,
	}
	r.compat = compat.NewChecker(baselineSource{r: r})
	r.resolver = ref.NewResolver(refSource{r: r})
	r.validator = validate.NewValidator(r.resolver, r.validateCache)
	return r
}

// Register 把草稿版本登记为已注册版本，依次执行引用解析、兼容性检查、索引更新与通知。
func (r *Registry) Register(v model.Version) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := v.Validate(); err != nil {
		return err
	}
	if v.State != model.Draft {
		return fmt.Errorf("version %s@%d must be drafted before registration", v.Name, v.Number)
	}
	existing, alreadyStaged := r.versionByNameNumber(v.Name, v.Number)
	if alreadyStaged && existing.State != model.Draft {
		return fmt.Errorf("version %s@%d already exists", v.Name, v.Number)
	}
	if _, err := r.resolver.Resolve(v.Name, v); err != nil {
		return err
	}
	if _, ok := r.latestRegistered(v.Name); ok {
		result, err := r.compat.CheckAgainstLatest(v.Name, v, model.Backward)
		if err != nil {
			return fmt.Errorf("compatibility check failed: %w", err)
		}
		if !result.Compatible {
			return fmt.Errorf("registration rejected: %s", result.Reason)
		}
	}
	now := r.now()
	promoted := v
	promoted.State = model.Registered
	promoted.CreatedAt = now
	if err := r.resolver.Reindex(v.Name, promoted); err != nil {
		return err
	}
	if alreadyStaged {
		existing.State = model.Registered
		existing.CreatedAt = now
		existing.Fields = promoted.Fields
	} else {
		r.versions[v.Name] = append(r.versions[v.Name], &promoted)
	}
	r.markSuperseded(v.Name, promoted.Number)
	r.compatCache.Invalidate(v.Name)
	r.compat.ResetBaseline(v.Name)
	r.notifier.Publish(model.Event{Kind: model.EventRegistered, Schema: v.Name, Version: v.Number, At: now})
	return nil
}

// Stage 以草稿状态暂存一个版本，供后续登记或兼容性预检使用。
func (r *Registry) Stage(v model.Version) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := v.Validate(); err != nil {
		return err
	}
	if _, ok := r.versionByNameNumber(v.Name, v.Number); ok {
		return fmt.Errorf("version %s@%d already exists", v.Name, v.Number)
	}
	draft := v
	draft.State = model.Draft
	draft.CreatedAt = r.now()
	r.versions[v.Name] = append(r.versions[v.Name], &draft)
	return nil
}

// CheckCompatibility 检查候选版本相对最新已注册版本的兼容性，并缓存结论。
func (r *Registry) CheckCompatibility(name string, candidateNumber int, mode model.CompatMode) (model.CompatResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	candidate, ok := r.versionByNameNumber(name, candidateNumber)
	if !ok {
		return model.CompatResult{}, fmt.Errorf("version %s@%d not found", name, candidateNumber)
	}
	key := r.compatCache.Key(name, candidateNumber, mode)
	if cached, ok := r.compatCache.Get(key); ok {
		return cached, nil
	}
	result, err := r.compat.CheckAgainstLatest(name, *candidate, mode)
	if err != nil {
		return model.CompatResult{}, err
	}
	r.compatCache.Set(key, result)
	return result, nil
}

// CheckAllCompatibility 检查 schema 全部已注册版本两两之间的兼容性。
func (r *Registry) CheckAllCompatibility(name string, mode model.CompatMode) ([]model.PairResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	versions := r.registeredVersions(name)
	if len(versions) < 2 {
		return nil, fmt.Errorf("need at least two registered versions for %s", name)
	}
	pairs, err := compat.CheckAllPairs(versions, mode)
	if err != nil {
		return nil, err
	}
	summary := pairSummary(pairs)
	if len(summary) == 0 && len(pairs) > 0 {
		return nil, fmt.Errorf("compatibility traversal produced no summary")
	}
	return pairs, nil
}

// pairSummary 汇总版本对检查结果；当前实现只统计候选版本之前的组合。
func pairSummary(pairs []model.PairResult) map[int]int {
	summary := make(map[int]int)
	for _, pair := range pairs {
		summary[pair.Candidate.Number]++
	}
	return summary
}

// Validate 按指定版本的 schema 校验数据文档。
func (r *Registry) Validate(name string, number int, doc map[string]any) (model.ValidationResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	version, ok := r.versionByNameNumber(name, number)
	if !ok {
		return model.ValidationResult{}, fmt.Errorf("version %s@%d not found", name, number)
	}
	if version.State != model.Registered {
		return model.ValidationResult{}, fmt.Errorf("version %s@%d is not registered", name, number)
	}
	return r.validator.Validate(*version, doc)
}
