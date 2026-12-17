package mobile

import (
	"fmt"
	"math"
	"math/rand"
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
	world := NewWorld(map[core.NodeID]Position{
		"A": {X: 0, Y: 0},
	})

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

func TestUnitDiskNeighborsExcludeSelfAndReturnEmptyWhenNone(t *testing.T) {
	world := NewWorld(map[core.NodeID]Position{
		"A": {X: 0, Y: 0},
		"B": {X: 10, Y: 10},
	})
	topology := NewUnitDisk(world, 1)

	got := topology.Neighbors("A")
	if len(got) != 0 {
		t.Fatalf("Neighbors(A) = %v, want empty result", got)
	}
	if topology.HasEdge("A", "A") {
		t.Fatal("a node must not be its own neighbor")
	}
}

func TestUnitDiskNeighborsPanicsWhenNodeIsMissing(t *testing.T) {
	world := NewWorld(map[core.NodeID]Position{
		"A": {X: 0, Y: 0},
	})
	topology := NewUnitDisk(world, 1)

	defer func() {
		if recovered := recover(); recovered == nil {
			t.Fatal("Neighbors() did not panic when the requested node was missing")
		}
	}()
	topology.Neighbors("missing")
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

func equalUnitDiskNodeIDs(a, b []core.NodeID) bool {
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

// Property tests use a fixed seed so failures can be reproduced exactly.
func TestUnitDiskPropertiesForRandomPoints(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	const (
		numberOfCases = 1000
		numberOfNodes = 12
	)

	for caseNumber := 0; caseNumber < numberOfCases; caseNumber++ {
		positions := make(map[core.NodeID]Position, numberOfNodes)
		nodeIDs := make([]core.NodeID, numberOfNodes)

		for i := 0; i < numberOfNodes; i++ {
			id := core.NodeID(fmt.Sprintf("node-%02d", i))
			nodeIDs[i] = id
			positions[id] = randomUnitDiskPosition(rng)
		}

		world := NewWorld(positions)
		radius := rng.Float64() * 1500
		topology := NewUnitDisk(world, radius)

		for _, a := range nodeIDs {
			neighbors := topology.Neighbors(a)
			neighborSet := make(map[core.NodeID]bool, len(neighbors))

			for _, neighbor := range neighbors {
				if neighborSet[neighbor] {
					t.Fatalf("case %d: Neighbors(%q) contains duplicate %q",
						caseNumber, a, neighbor)
				}
				neighborSet[neighbor] = true
			}

			for _, b := range nodeIDs {
				if a == b {
					if topology.HasEdge(a, b) || neighborSet[b] {
						t.Fatalf("case %d: node %q is connected to itself",
							caseNumber, a)
					}
					continue
				}

				// Property 1: communication edges are symmetric.
				edgeAB := topology.HasEdge(a, b)
				edgeBA := topology.HasEdge(b, a)

				if edgeAB != edgeBA {
					t.Fatalf("case %d: edge symmetry failed for %q and %q",
						caseNumber, a, b)
				}

				// Property 2: an edge exists exactly when distance <= radius.
				wantEdge := world.Distance(a, b) <= radius

				if edgeAB != wantEdge {
					t.Fatalf("case %d: HasEdge(%q, %q) = %v, want %v (distance=%g, radius=%g)",
						caseNumber, a, b, edgeAB, wantEdge,
						world.Distance(a, b), radius)
				}

				// Property 3: Neighbors contains exactly the nodes with an edge.
				if neighborSet[b] != edgeAB {
					t.Fatalf("case %d: Neighbors(%q) membership for %q = %v, HasEdge = %v",
						caseNumber, a, b, neighborSet[b], edgeAB)
				}
			}

			if len(neighborSet) != len(neighbors) {
				t.Fatalf("case %d: Neighbors(%q) contains duplicates",
					caseNumber, a)
			}
		}

		// Property 4: increasing the radius cannot remove an existing edge.
		largerRadius := radius + rng.Float64()*1500
		largerTopology := NewUnitDisk(world, largerRadius)

		for _, a := range nodeIDs {
			for _, b := range nodeIDs {
				if topology.HasEdge(a, b) && !largerTopology.HasEdge(a, b) {
					t.Fatalf("case %d: edge %q-%q disappeared when radius increased from %g to %g",
						caseNumber, a, b, radius, largerRadius)
				}
			}
		}
	}
}

func randomUnitDiskPosition(rng *rand.Rand) Position {
	const coordinateLimit = 1000.0

	return Position{
		X: (rng.Float64()*2 - 1) * coordinateLimit,
		Y: (rng.Float64()*2 - 1) * coordinateLimit,
	}
}
