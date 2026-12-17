package flooding_test

import (
	"io"
	"math"
	"strings"
	"testing"

	"diasim/examples/flooding"
	"diasim/pkg/core"
	"diasim/pkg/geometry"
	"diasim/pkg/mobile"
)

// movingFlooding embeds the existing flooding algorithm and adds only
// start-time movement. The production flooding implementation is unchanged.
type movingFlooding struct {
	*flooding.Algorithm
	moves map[core.NodeID]geometry.Position
}

func (m movingFlooding) OnStart(n *core.Node) {
	m.Algorithm.OnStart(n)
	if target, ok := m.moves[n.ID()]; ok {
		n.MoveTo(target, math.Inf(1))
	}
}

func runMovingFlooding(ids []core.NodeID, world *mobile.World, moves map[core.NodeID]geometry.Position, maxSteps int) (*core.Simulator, int) {
	topo := mobile.NewUnitDisk(world, 1)
	algo := movingFlooding{
		Algorithm: &flooding.Algorithm{Initiator: ids[0], Value: "moving-flood"},
		moves:     moves,
	}
	sim := core.New(core.SimConfig{
		Nodes:     ids,
		Topology:  topo,
		Mover:     world,
		Algorithm: algo,
		Delay:     &core.FixedDelay{Min: 1, Max: 1},
		Seed:      42,
		Mode:      core.ModeSequential,
		MaxSteps:  maxSteps,
		LogOutput: io.Discard,
	})
	steps := sim.Run()
	return sim, steps
}

func TestMovingFloodingNobodyMoves(t *testing.T) {
	ids := nodeIDs("A", "B", "C")
	world := mobile.NewWorld(map[core.NodeID]geometry.Position{
		"A": {X: 0, Y: 0},
		"B": {X: 1, Y: 0},
		"C": {X: 10, Y: 0},
	})
	sim, _ := runMovingFlooding(ids, world, map[core.NodeID]geometry.Position{}, 100)

	if !flooding.Received(sim, "B") {
		t.Fatal("B should receive the flood from A")
	}
	if flooding.Received(sim, "C") {
		t.Fatal("C should not receive the flood while out of range")
	}
	if got := world.Position("C"); got != (geometry.Position{X: 10, Y: 0}) {
		t.Fatalf("C moved unexpectedly: %+v", got)
	}
}

func TestMovingFloodingCBecomesNeighborAfterMoving(t *testing.T) {
	ids := nodeIDs("A", "B", "C")
	world := mobile.NewWorld(map[core.NodeID]geometry.Position{
		"A": {X: 0, Y: 0},
		"B": {X: 1, Y: 0},
		"C": {X: 10, Y: 0},
	})
	moves := map[core.NodeID]geometry.Position{"C": {X: 2, Y: 0}}
	sim, _ := runMovingFlooding(ids, world, moves, 100)

	if !flooding.Received(sim, "B") || !flooding.Received(sim, "C") {
		t.Fatalf("expected B and C to receive after C moves; B=%v C=%v", flooding.Received(sim, "B"), flooding.Received(sim, "C"))
	}
	if got := world.Position("C"); got != (geometry.Position{X: 2, Y: 0}) {
		t.Fatalf("C final position = %+v, want (2,0)", got)
	}
}

func TestMovingFloodingInFlightMessageDeliveredButACKDropped(t *testing.T) {
	ids := nodeIDs("A", "B")
	world := mobile.NewWorld(map[core.NodeID]geometry.Position{
		"A": {X: 0, Y: 0},
		"B": {X: 1, Y: 0},
	})
	moves := map[core.NodeID]geometry.Position{"B": {X: 10, Y: 0}}
	const maxSteps = 40
	sim, steps := runMovingFlooding(ids, world, moves, maxSteps)

	if !flooding.Received(sim, "B") {
		t.Fatal("B should receive the FLOOD message that was already in flight")
	}
	if steps != maxSteps {
		t.Fatalf("simulation processed %d steps, want MaxSteps=%d because retries continue", steps, maxSteps)
	}

	foundDroppedAck := false
	for _, entry := range sim.Logger().Entries() {
		if entry.Kind == "MSG_DROP" && strings.Contains(entry.Details, "from=B") && strings.Contains(entry.Details, "not a neighbor") {
			foundDroppedAck = true
			break
		}
	}
	if !foundDroppedAck {
		t.Fatal("expected B's ACK to be dropped after B moved out of A's range")
	}
	if got := world.Position("B"); got != (geometry.Position{X: 10, Y: 0}) {
		t.Fatalf("B final position = %+v, want (10,0)", got)
	}
}
