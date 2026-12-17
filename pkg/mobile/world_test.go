package mobile

import (
	"math"
	"testing"

	"diasim/pkg/core"
	"diasim/pkg/geometry"
)

func TestWorldGetInitialPosition(t *testing.T) {
	id := core.NodeID("A")
	expected := geometry.Position{X: 2, Y: 3}

	world := NewWorld(map[core.NodeID]geometry.Position{
		id: expected,
	})

	got := world.Position(id)
	if got != expected {
		t.Fatalf("Position() = %v, want %v", got, expected)
	}
}

func TestWorldDistance(t *testing.T) {
	world := NewWorld(map[core.NodeID]geometry.Position{
		"A": {X: 0, Y: 0},
		"B": {X: 3, Y: 4},
	})

	got := world.Distance("A", "B")
	if math.Abs(got-5) > 1e-9 {
		t.Fatalf("Distance() = %v, want 5", got)
	}
}

func TestWorldPositionPanicsWhenPositionIsMissing(t *testing.T) {
	world := NewWorld(map[core.NodeID]geometry.Position{
		"A": {X: 0, Y: 0},
	})

	defer func() {
		if recovered := recover(); recovered == nil {
			t.Fatal("Position() did not panic when a node position was missing")
		}
	}()

	world.Position("B")
}

func TestWorldDistancePanicsWhenPositionIsMissing(t *testing.T) {
	world := NewWorld(map[core.NodeID]geometry.Position{
		"A": {X: 0, Y: 0},
	})

	defer func() {
		if recovered := recover(); recovered == nil {
			t.Fatal("Distance() did not panic when a node position was missing")
		}
	}()

	world.Distance("A", "B")
}

func TestWorldCopiesInitialPositions(t *testing.T) {
	initial := map[core.NodeID]geometry.Position{
		"A": {X: 1, Y: 2},
	}
	world := NewWorld(initial)

	initial["A"] = geometry.Position{X: 9, Y: 9}

	got := world.Position("A")
	want := geometry.Position{X: 1, Y: 2}
	if got != want {
		t.Fatalf("Position() = %v after changing input map, want %v", got, want)
	}
}

func TestWorldMoveRespectsMaxStepAndUpdatesPosition(t *testing.T) {
	world := NewWorld(map[core.NodeID]geometry.Position{
		"A": {X: 0, Y: 0},
	})
	target := geometry.Position{X: 3, Y: 4}

	from, to := world.Move("A", target, 2)
	want := geometry.Position{X: 1.2, Y: 1.6}

	if from != (geometry.Position{X: 0, Y: 0}) {
		t.Fatalf("Move() from = %v, want (0,0)", from)
	}
	if math.Abs(to.X-want.X) > 1e-9 || math.Abs(to.Y-want.Y) > 1e-9 {
		t.Fatalf("Move() to = %v, want %v", to, want)
	}
	if got := world.Position("A"); got != to {
		t.Fatalf("World position after Move() = %v, want %v", got, to)
	}
	if moved := from.DistanceTo(to); moved > 2+1e-9 {
		t.Fatalf("node moved %v units, exceeding maxStep 2", moved)
	}
}

func TestWorldMoveWithInfiniteMaxStepReachesTarget(t *testing.T) {
	world := NewWorld(map[core.NodeID]geometry.Position{
		"A": {X: 0, Y: 0},
	})
	target := geometry.Position{X: 10, Y: -4}

	from, to := world.Move("A", target, math.Inf(1))
	if from != (geometry.Position{X: 0, Y: 0}) {
		t.Fatalf("Move() from = %v, want (0,0)", from)
	}
	if to != target {
		t.Fatalf("Move() to = %v, want target %v", to, target)
	}
	if got := world.Position("A"); got != target {
		t.Fatalf("World position = %v, want target %v", got, target)
	}
}

func equalNodeIDs(a, b []core.NodeID) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
