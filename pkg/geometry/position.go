package geometry

import (
	"math"
)

// Position represents a point or displacement in two-dimensional space.
type Position struct {
	X float64
	Y float64
}

// Add returns the sum of p and other.
func (p Position) Add(other Position) Position {
	return Position{X: p.X + other.X, Y: p.Y + other.Y}
}

// Sub returns the difference between p and other.
func (p Position) Sub(other Position) Position {
	return Position{X: p.X - other.X, Y: p.Y - other.Y}
}

// Scale returns p multiplied by scalar.
func (p Position) Scale(scalar float64) Position {
	return Position{X: p.X * scalar, Y: p.Y * scalar}
}

// Norm returns the length of p interpreted as a vector.
func (p Position) Norm() float64 {
	return math.Hypot(p.X, p.Y)
}

// DistanceTo calculates the Euclidean distance to another position.
func (p Position) DistanceTo(other Position) float64 {
	return p.Sub(other).Norm()
}

// MoveTowards returns the point reached by moving from p towards target
// by at most maxStep. It stops at target rather than overshooting it.
// A zero distance returns p unchanged. Positive infinity moves directly
// to target. Negative or NaN maxStep values are rejected.
func (p Position) MoveTowards(target Position, maxStep float64) Position {
	if maxStep < 0 || math.IsNaN(maxStep) {
		panic("maxStep must be non-negative and not NaN")
	}

	delta := target.Sub(p)
	distance := delta.Norm()
	if distance == 0 {
		return p
	}
	if math.IsInf(maxStep, 1) || distance <= maxStep {
		return target
	}
	if maxStep == 0 {
		return p
	}

	return p.Add(delta.Scale(maxStep / distance))
}
