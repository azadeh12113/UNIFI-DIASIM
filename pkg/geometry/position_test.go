package geometry

import (
	"math"
	"math/rand"
	"testing"
)

func almostEqual(a, b float64) bool {
	const epsilon = 1e-9
	return math.Abs(a-b) <= epsilon*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}

func TestMoveTowardsBasicCases(t *testing.T) {
	start := Position{X: 0, Y: 0}
	target := Position{X: 10, Y: 0}

	if got := start.MoveTowards(target, 3); got != (Position{X: 3, Y: 0}) {
		t.Fatalf("MoveTowards step: got %+v", got)
	}
	if got := start.MoveTowards(target, 20); got != target {
		t.Fatalf("MoveTowards should stop at target: got %+v", got)
	}
	if got := start.MoveTowards(start, 3); got != start {
		t.Fatalf("zero-distance movement changed position: got %+v", got)
	}
	if got := start.MoveTowards(target, math.Inf(1)); got != target {
		t.Fatalf("infinite step should reach target: got %+v", got)
	}
	if got := start.MoveTowards(target, 0); got != start {
		t.Fatalf("zero step should not move: got %+v", got)
	}
}

func TestMoveTowardsPropertiesOnRandomPoints(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 10000; i++ {
		p := Position{X: rng.Float64()*200 - 100, Y: rng.Float64()*200 - 100}
		target := Position{X: rng.Float64()*200 - 100, Y: rng.Float64()*200 - 100}
		maxStep := rng.Float64() * 50

		got := p.MoveTowards(target, maxStep)
		moved := p.DistanceTo(got)
		remaining := got.DistanceTo(target)
		original := p.DistanceTo(target)

		if moved > maxStep+1e-8 {
			t.Fatalf("case %d: moved %.12f > maxStep %.12f", i, moved, maxStep)
		}
		if remaining > original+1e-8 {
			t.Fatalf("case %d: result moved farther from target (before %.12f, after %.12f)", i, original, remaining)
		}
		if !almostEqual(moved+remaining, original) && original > maxStep {
			t.Fatalf("case %d: unexpected distance accounting: moved=%v remaining=%v original=%v", i, moved, remaining, original)
		}
	}
}

func TestMoveTowardsRejectsInvalidMaxStep(t *testing.T) {
	p := Position{}
	target := Position{X: 1}
	for _, step := range []float64{-1, math.NaN(), math.Inf(-1)} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("expected panic for maxStep=%v", step)
				}
			}()
			p.MoveTowards(target, step)
		}()
	}
}
