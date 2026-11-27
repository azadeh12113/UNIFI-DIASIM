package mobile

import (
	"math"
	"testing"

	"diasim/pkg/core"
)

func TestUnitDiskNeighborsUsesFixedRadius(t *testing.T) {
	world := NewWorld(map[core.NodeID]Position{
		"A": {X: 0, Y: 0},
		"B": {X: 2, Y: 0},
		"C": {X: 3, Y: 0},
		"D": {X: 3.01, Y: 0},
	})
	topology := NewUnitDisk(world, 3)

	if got, want := topology.Neighbors("A"), []core.NodeID{"B", "C"}; !equalNodeIDs(got, want) {
		t.Fatalf("Neighbors(A) = %v, want %v", got, want)
	}
}

func TestUnitDiskHasSymmetricEdges(t *testing.T) {
	world := NewWorld(map[core.NodeID]Position{
		"A": {X: 0, Y: 0},
		"B": {X: 2, Y: 0},
		"C": {X: 5, Y: 0},
	})
	topology := NewUnitDisk(world, 2)

	for _, a := range []core.NodeID{"A", "B", "C"} {
		for _, b := range []core.NodeID{"A", "B", "C"} {
			if topology.HasEdge(a, b) != topology.HasEdge(b, a) {
				t.Errorf("HasEdge(%q, %q) differs from HasEdge(%q, %q)", a, b, b, a)
			}
		}
	}
}

func TestUnitDiskHasEdgeMatchesDistance(t *testing.T) {
	world := NewWorld(map[core.NodeID]Position{
		"A": {X: 0, Y: 0},
		"B": {X: 3, Y: 4},
		"C": {X: 6, Y: 0},
	})
	topology := NewUnitDisk(world, 5)

	for _, a := range []core.NodeID{"A", "B", "C"} {
		for _, b := range []core.NodeID{"A", "B", "C"} {
			want := a != b && world.Distance(a, b) <= 5
			if got := topology.HasEdge(a, b); got != want {
				t.Errorf("HasEdge(%q, %q) = %v, want %v", a, b, got, want)
			}
		}
	}
}

func TestUnitDiskNeighborsMatchHasEdge(t *testing.T) {
	world := NewWorld(map[core.NodeID]Position{
		"A": {X: 0, Y: 0},
		"B": {X: 1, Y: 0},
		"C": {X: 0, Y: 2},
		"D": {X: 5, Y: 5},
	})
	topology := NewUnitDisk(world, 2)

	for _, id := range []core.NodeID{"A", "B", "C", "D"} {
		got := topology.Neighbors(id)
		for _, other := range []core.NodeID{"A", "B", "C", "D"} {
			if id == other {
				continue
			}
			if containsNodeID(got, other) != topology.HasEdge(id, other) {
				t.Errorf("Neighbors(%q) and HasEdge(%q, %q) disagree", id, id, other)
			}
		}
	}
}

func TestUnitDiskLargerRadiusDoesNotRemoveEdges(t *testing.T) {
	world := NewWorld(map[core.NodeID]Position{
		"A": {X: 0, Y: 0},
		"B": {X: 2, Y: 0},
		"C": {X: 4, Y: 0},
	})
	small := NewUnitDisk(world, 1)
	large := NewUnitDisk(world, 3)

	for _, a := range []core.NodeID{"A", "B", "C"} {
		for _, b := range []core.NodeID{"A", "B", "C"} {
			if small.HasEdge(a, b) && !large.HasEdge(a, b) {
				t.Errorf("edge %q-%q exists at radius 1 but not radius 3", a, b)
			}
		}
	}
}

func TestUnitDiskPositiveInfiniteRadiusCreatesFullMesh(t *testing.T) {
	world := NewWorld(map[core.NodeID]Position{
		"A": {X: 0, Y: 0},
		"B": {X: 100, Y: 100},
		"C": {X: -50, Y: 25},
	})
	topology := NewUnitDisk(world, math.Inf(1))

	for _, id := range []core.NodeID{"A", "B", "C"} {
		got := topology.Neighbors(id)
		want := make([]core.NodeID, 0, 2)
		for _, other := range []core.NodeID{"A", "B", "C"} {
			if other != id {
				want = append(want, other)
			}
		}
		if !equalNodeIDs(got, want) {
			t.Errorf("Neighbors(%q) = %v, want %v", id, got, want)
		}
	}
}

func TestNewUnitDiskPanicsForInvalidRadius(t *testing.T) {
	world := NewWorld(map[core.NodeID]Position{"A": {X: 0, Y: 0}})
	for _, radius := range []float64{-1, math.NaN(), math.Inf(-1)} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("NewUnitDisk() did not panic for radius %v", radius)
				}
			}()
			NewUnitDisk(world, radius)
		}()
	}
}

func TestUnitDiskNeighborsAreSortedDeterministically(t *testing.T) {
	world := NewWorld(map[core.NodeID]Position{
		"D": {X: 1, Y: 0},
		"B": {X: 1, Y: 0},
		"C": {X: 1, Y: 0},
		"A": {X: 0, Y: 0},
	})
	got := NewUnitDisk(world, 1).Neighbors("A")
	want := []core.NodeID{"B", "C", "D"}
	if !equalNodeIDs(got, want) {
		t.Fatalf("Neighbors(A) = %v, want sorted %v", got, want)
	}
}

func TestUnitDiskZeroRadiusIncludesDistinctNodesAtSamePosition(t *testing.T) {
	world := NewWorld(map[core.NodeID]Position{
		"A": {X: 1, Y: 1},
		"B": {X: 1, Y: 1},
	})
	topology := NewUnitDisk(world, 0)
	if got, want := topology.Neighbors("A"), []core.NodeID{"B"}; !equalNodeIDs(got, want) {
		t.Fatalf("Neighbors(A) = %v, want %v", got, want)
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

func containsNodeID(ids []core.NodeID, target core.NodeID) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}
