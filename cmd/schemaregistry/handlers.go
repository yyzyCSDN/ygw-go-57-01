package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"schemaregistry/internal/compat"
	"schemaregistry/internal/model"
)

func writeJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}

func readJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

// handleHealth 返回服务健康状态。
func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"uptime":  a.Uptime(),
		"service": "schemaregistry",
	})
}

// handleBrowse 返回 schema 浏览页面。
func (a *App) handleBrowse(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(a.config.WebDir, "browse.html")
	content, err := os.ReadFile(path)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "browse page unavailable"})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(content)
}

type schemaView struct {
	Name     string        `json:"name"`
	Versions []versionView `json:"versions"`
	Baseline int           `json:"baseline"`
	Refs     []refView     `json:"refs"`
}

type versionView struct {
	Number int      `json:"number"`
	State  string   `json:"state"`
	Fields []string `json:"fields"`
}

type refView struct {
	Name    string `json:"name"`
	Version int    `json:"version"`
	State   string `json:"state"`
}

// handleStatus 返回注册中心快照。
func (a *App) handleStatus(w http.ResponseWriter, r *http.Request) {
	reg := a.reg
	schemas := make([]schemaView, 0)
	for _, schema := range reg.Schemas() {
		view := schemaView{Name: schema.Name}
		refs := make([]refView, 0)
		for _, target := range reg.RefTargets(schema.Name) {
			state, _ := reg.RefStateOf(schema.Name, target.Name)
			refs = append(refs, refView{Name: target.Name, Version: target.Version, State: state.String()})
		}
		for _, version := range reg.Versions(schema.Name) {
			fields := make([]string, 0, len(version.Fields))
			for _, field := range version.Fields {
				fields = append(fields, field.Name+":"+string(field.Type))
			}
			view.Versions = append(view.Versions, versionView{
				Number: version.Number,
				State:  version.State.String(),
				Fields: fields,
			})
		}
		view.Refs = refs
		if baseline, ok := reg.LatestVersion(schema.Name); ok {
			view.Baseline = baseline.Number
		}
		schemas = append(schemas, view)
	}
	baselines := make(map[string]int, 0)
	for _, snapshot := range reg.CompatBaselines() {
		baselines[snapshot.Name] = snapshot.Version.Number
	}
	handles := reg.HandleStatus()
	writeJSON(w, http.StatusOK, map[string]any{
		"schemas":       schemas,
		"baselines":     baselines,
		"handles":       map[string]any{"open": handles.Open, "max": handles.Max, "describe": handles.Describe()},
		"compat_cache":  reg.CompatCacheSize(),
		"validate_cache": reg.ValidateCacheSize(),
		"events":        len(reg.Events()),
	})
}

type fieldInput struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	Ref      string `json:"ref,omitempty"`
}

type registerInput struct {
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Number      int          `json:"number"`
	Fields      []fieldInput `json:"fields"`
}

// handleRegister 暂存并登记一个新版本。
func (a *App) handleRegister(w http.ResponseWriter, r *http.Request) {
	var input registerInput
	if err := readJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body: " + err.Error()})
		return
	}
	version, err := buildVersion(input)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := a.reg.Stage(version); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	if err := a.reg.Register(version); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"schema": input.Name, "version": input.Number, "status": "registered"})
}

func buildVersion(input registerInput) (model.Version, error) {
	fields := make([]model.Field, 0, len(input.Fields))
	for _, item := range input.Fields {
		fields = append(fields, model.Field{
			Name:     item.Name,
			Type:     model.FieldType(item.Type),
			Required: item.Required,
			Ref:      item.Ref,
		})
	}
	return model.Version{
		Name:   input.Name,
		Number: input.Number,
		Fields: fields,
		State:  model.Draft,
	}, nil
}

type rollbackInput struct {
	Target int `json:"target"`
}

// handleRollback 回滚 schema 到指定版本。
func (a *App) handleRollback(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	var input rollbackInput
	if err := readJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body: " + err.Error()})
		return
	}
	if err := a.reg.Rollback(name, input.Target); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"schema": name, "target": input.Target, "status": "rolled-back"})
}

// handleCompat 返回候选版本与最新版本的兼容性结论。
func (a *App) handleCompat(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	number, err := strconv.Atoi(r.URL.Query().Get("version"))
	if err != nil || number <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "version must be a positive integer"})
		return
	}
	mode, err := parseMode(r.URL.Query().Get("mode"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	result, err := a.reg.CheckCompatibility(name, number, mode)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"compatible": result.Compatible,
		"reason":     result.Reason,
		"base":       result.BaseNumber,
		"candidate":  result.CandidateNumber,
		"mode":       result.Mode.String(),
	})
}

// handleCompatAll 返回全部版本对的兼容性结论。
func (a *App) handleCompatAll(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	mode, err := parseMode(r.URL.Query().Get("mode"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	pairs, err := a.reg.CheckAllCompatibility(name, mode)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	view := make([]map[string]any, 0, len(pairs))
	for _, pair := range pairs {
		view = append(view, map[string]any{
			"base":       pair.Base.Number,
			"candidate":  pair.Candidate.Number,
			"compatible": pair.Result.Compatible,
			"reason":     pair.Result.Reason,
		})
	}
	incompatible := len(compat.IncompatiblePairs(pairs))
	writeJSON(w, http.StatusOK, map[string]any{"schema": name, "pairs": view, "incompatible": incompatible})
}

type validateInput struct {
	Name    string         `json:"name"`
	Version int            `json:"version"`
	Doc     map[string]any `json:"doc"`
}

// handleValidate 校验一份数据文档。
func (a *App) handleValidate(w http.ResponseWriter, r *http.Request) {
	var input validateInput
	if err := readJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body: " + err.Error()})
		return
	}
	result, err := a.reg.Validate(input.Name, input.Version, input.Doc)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"valid":      result.Valid,
		"errors":     result.Errors,
		"error_text": result.ErrorText(),
	})
}

func parseMode(value string) (model.CompatMode, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "backward":
		return model.Backward, nil
	case "forward":
		return model.Forward, nil
	case "full":
		return model.Full, nil
	default:
		return model.Backward, fmt.Errorf("unknown mode %q", value)
	}
}
