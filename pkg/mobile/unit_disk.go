package mobile

import (
	"fmt"
	"math"
	"sort"

	"diasim/pkg/core"
)

// UnitDisk defines communication links between nodes whose distance is at
// most its fixed communication radius.
type UnitDisk struct {
	world  *World
	radius float64
}

// NewUnitDisk creates a topology with one communication radius shared by all
// nodes. Negative and NaN radii are invalid; positive infinity is allowed.
func NewUnitDisk(w *World, radius float64) *UnitDisk {
	if w == nil {
		panic("cannot create UnitDisk with nil world")
	}
	if radius < 0 || math.IsNaN(radius) {
		panic(fmt.Sprintf("invalid communication radius %v: radius must be non-negative and not NaN", radius))
	}

	return &UnitDisk{world: w, radius: radius}
}

// Neighbors returns all nodes within the fixed radius of id, excluding id.
// Nodes exactly radius units away are included. Results are sorted by NodeID
// to keep their order deterministic.
func (u *UnitDisk) Neighbors(id core.NodeID) []core.NodeID {
	center := u.world.Position(id)
	neighbors := make([]core.NodeID, 0)

	for otherID, otherPosition := range u.world.positions {
		if otherID == id {
			continue
		}
		if center.DistanceTo(otherPosition) <= u.radius {
			neighbors = append(neighbors, otherID)
		}
	}

	sort.Slice(neighbors, func(i, j int) bool {
		return neighbors[i] < neighbors[j]
	})
	return neighbors
}

// HasEdge reports whether two distinct nodes are within the fixed radius.
func (u *UnitDisk) HasEdge(from, to core.NodeID) bool {
	if from == to {
		// Validate that the node exists, consistently with Neighbors.
		u.world.Position(from)
		return false
	}
	return u.world.Distance(from, to) <= u.radius
}

// Compile-time check that UnitDisk implements the simulator topology interface.
var _ core.TopologyReader = (*UnitDisk)(nil)
