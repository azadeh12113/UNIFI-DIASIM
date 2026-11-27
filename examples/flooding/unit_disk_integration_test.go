package flooding_test

import (
	"io"
	"math"
	"reflect"
	"testing"

	"diasim/examples/flooding"
	"diasim/pkg/core"
	"diasim/pkg/mobile"
	"diasim/pkg/topology"
)

// squareGridTopology builds the static 2x2 grid used as the reference graph.
// Nodes are one unit apart horizontally and vertically; diagonals are not edges.
func squareGridTopology(ids []core.NodeID) *topology.Graph {
	g := topology.New()
	for _, id := range ids {
		g.AddNode(id)
	}
	g.AddBiEdge(ids[0], ids[1])
	g.AddBiEdge(ids[0], ids[2])
	g.AddBiEdge(ids[1], ids[3])
	g.AddBiEdge(ids[2], ids[3])
	return g
}

func squareGridWorld(ids []core.NodeID) *mobile.World {
	return mobile.NewWorld(map[core.NodeID]mobile.Position{
		ids[0]: {X: 0, Y: 0},
		ids[1]: {X: 1, Y: 0},
		ids[2]: {X: 0, Y: 1},
		ids[3]: {X: 1, Y: 1},
	})
}

func runFloodingWithTopology(ids []core.NodeID, topo core.TopologyReader, seed int64) *core.Simulator {
	sim := core.New(core.SimConfig{
		Nodes:     ids,
		Topology:  topo,
		Algorithm: &flooding.Algorithm{Initiator: ids[0], Value: "unit-disk-integration"},
		Delay:     &core.FixedDelay{Min: 1, Max: 1},
		Seed:      seed,
		Mode:      core.ModeSequential,
		LogOutput: io.Discard,
	})
	sim.Run()
	return sim
}

func TestUnitDiskMatchesStaticGridAndFlooding(t *testing.T) {
	ids := nodeIDs("A", "B", "C", "D")
	staticGrid := squareGridTopology(ids)
	unitDisk := mobile.NewUnitDisk(squareGridWorld(ids), 1)

	// First compare the complete graph, including the absence of diagonal edges.
	for _, from := range ids {
		for _, to := range ids {
			if got, want := unitDisk.HasEdge(from, to), staticGrid.HasEdge(from, to); got != want {
				t.Errorf("edge %s -> %s: UnitDisk=%v, static grid=%v", from, to, got, want)
			}
		}
		if got, want := unitDisk.Neighbors(from), staticGrid.Neighbors(from); !reflect.DeepEqual(got, want) {
			t.Errorf("neighbors of %s: UnitDisk=%v, static grid=%v", from, got, want)
		}
	}

	// Then run the existing flooding algorithm on both graphs with identical
	// sequential execution, seed, and fixed message delay.
	const seed = 42
	staticResult := runFloodingWithTopology(ids, staticGrid, seed)
	unitDiskResult := runFloodingWithTopology(ids, unitDisk, seed)

	for _, id := range ids {
		if got, want := flooding.Received(unitDiskResult, id), flooding.Received(staticResult, id); got != want {
			t.Errorf("node %s received mismatch: UnitDisk=%v, static=%v", id, got, want)
		}
		gotValue, gotOK := flooding.ReceivedValue(unitDiskResult, id)
		wantValue, wantOK := flooding.ReceivedValue(staticResult, id)
		if gotOK != wantOK || gotValue != wantValue {
			t.Errorf("node %s value mismatch: UnitDisk=(%v,%v), static=(%v,%v)", id, gotValue, gotOK, wantValue, wantOK)
		}
	}

	staticEntries := staticResult.Logger().Entries()
	unitDiskEntries := unitDiskResult.Logger().Entries()
	if !reflect.DeepEqual(unitDiskEntries, staticEntries) {
		t.Errorf("flooding logs differ between static grid and UnitDisk runs")
	}
}

func TestUnitDiskInfiniteRadiusFloodsToAllNodes(t *testing.T) {
	ids := nodeIDs("A", "B", "C", "D")
	unitDisk := mobile.NewUnitDisk(squareGridWorld(ids), math.Inf(1))

	// Infinite radius must connect every distinct pair.
	for _, from := range ids {
		for _, to := range ids {
			if from == to {
				continue
			}
			if !unitDisk.HasEdge(from, to) {
				t.Errorf("expected full-mesh edge %s -> %s", from, to)
			}
		}
	}

	sim := runFloodingWithTopology(ids, unitDisk, 42)
	if !flooding.AllReceived(sim, ids) {
		t.Fatal("expected every node to receive the flood with infinite radius")
	}
}

func TestUnitDiskZeroRadiusDeliversNoMessages(t *testing.T) {
	ids := nodeIDs("A", "B", "C", "D")
	unitDisk := mobile.NewUnitDisk(squareGridWorld(ids), 0)
	sim := runFloodingWithTopology(ids, unitDisk, 42)

	// The initiator marks itself as received locally; no other node should
	// receive the value, and the simulator should deliver no messages.
	if !flooding.Received(sim, ids[0]) {
		t.Fatal("initiator should mark its own flood value as received")
	}
	for _, id := range ids[1:] {
		if flooding.Received(sim, id) {
			t.Errorf("node %s unexpectedly received a flood with zero radius", id)
		}
	}
	for _, entry := range sim.Logger().Entries() {
		if entry.Kind == "MSG_DELIVER" {
			t.Errorf("unexpected delivered message with zero radius: %s", entry.String())
		}
	}
}
