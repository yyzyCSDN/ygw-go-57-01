package cycle_test

import (
	"errors"
	"testing"

	"schemaregistry/internal/cycle"
	"schemaregistry/internal/model"
)

type faultyGraph struct {
	refs map[string][]model.RefTarget
	errs map[string]error
}

func (g *faultyGraph) RefsOf(name string) ([]model.RefTarget, error) {
	if err := g.errs[name]; err != nil {
		return nil, err
	}
	return g.refs[name], nil
}

func TestCycleDetectErrorNotSwallowed(t *testing.T) {
	graph := &faultyGraph{
		refs: map[string][]model.RefTarget{
			"a": {{Name: "b"}},
			"b": {{Name: "c"}},
			"c": {{Name: "a"}},
		},
		errs: map[string]error{"c": errors.New("graph unavailable")},
	}
	detector := cycle.NewDetector(8)
	if err := detector.Detect(graph, "a"); err == nil {
		t.Fatal("cycle detection failure must be reported")
	}
}
