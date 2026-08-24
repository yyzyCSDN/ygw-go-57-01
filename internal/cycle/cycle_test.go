package cycle

import (
	"testing"

	"schemaregistry/internal/model"
)

type staticGraph struct {
	refs map[string][]model.RefTarget
}

func (g *staticGraph) RefsOf(name string) ([]model.RefTarget, error) {
	return g.refs[name], nil
}

func TestDetectAcyclic(t *testing.T) {
	graph := &staticGraph{refs: map[string][]model.RefTarget{
		"a": {{Name: "b"}},
		"b": {{Name: "c"}},
		"c": nil,
	}}
	detector := NewDetector(8)
	if err := detector.Detect(graph, "a"); err != nil {
		t.Fatalf("acyclic graph must pass: %v", err)
	}
}

func TestWalkCollectsReachable(t *testing.T) {
	graph := &staticGraph{refs: map[string][]model.RefTarget{
		"a": {{Name: "b"}, {Name: "c"}},
		"b": nil,
		"c": nil,
	}}
	nodes, err := Walk(graph, "a")
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}
	if len(nodes) != 3 {
		t.Fatalf("expected 3 reachable nodes, got %d", len(nodes))
	}
}

func TestDetectorMaxDepth(t *testing.T) {
	graph := &staticGraph{refs: map[string][]model.RefTarget{
		"a": {{Name: "b"}},
		"b": {{Name: "c"}},
		"c": {{Name: "d"}},
		"d": {{Name: "e"}},
		"e": nil,
	}}
	detector := NewDetector(3)
	if err := detector.Detect(graph, "a"); err == nil {
		t.Fatal("chain longer than max depth must fail")
	}
}
