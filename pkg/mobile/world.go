package mobile

import (
	"fmt"

	"diasim/pkg/core"
	"diasim/pkg/geometry"
)

// World stores node positions and provides geometric operations.
type World struct {
	positions map[core.NodeID]geometry.Position
}

func NewWorld(initialPositions map[core.NodeID]geometry.Position) *World {
	positions := make(map[core.NodeID]geometry.Position, len(initialPositions))
	for id, position := range initialPositions {
		positions[id] = position
	}
	return &World{positions: positions}
}

func (w *World) Position(id core.NodeID) geometry.Position {
	position, ok := w.positions[id]
	if !ok {
		panic(fmt.Sprintf("position missing for node %q", id))
	}
	return position
}

func (w *World) Distance(a, b core.NodeID) float64 {
	return w.Position(a).DistanceTo(w.Position(b))
}

// Move advances a node towards target by at most maxStep and updates its
// position. It returns the position before and after the movement.
func (w *World) Move(id core.NodeID, target geometry.Position, maxStep float64) (from, to geometry.Position) {
	from = w.Position(id)
	to = from.MoveTowards(target, maxStep)
	w.positions[id] = to
	return from, to
}
