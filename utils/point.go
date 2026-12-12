package utils

type Point struct {
	X, Y int
}

type Vector struct {
	X, Y int
}

func (p Point) GetVector(other Point) Vector {
	return Vector{X: other.X - p.X, Y: other.Y - p.Y}
}

func (p Point) Add(v Vector) Point {
	return Point{X: p.X + v.X, Y: p.Y + v.Y}
}

func (v Vector) RotateRight() Vector {
	return Vector{X: -v.Y, Y: v.X}
}

func (v Vector) RotateLeft() Vector {
	return Vector{X: v.Y, Y: -v.X}
}

func (v Vector) Rotate180() Vector {
	return Vector{X: -v.X, Y: -v.Y}
}

func (p Point) ManhattanDistance(other Point) int {
	return Abs(p.X-other.X) + Abs(p.Y-other.Y)
}

var (
	VectorUp        = Vector{X: 0, Y: 1}
	VectorUpRight   = Vector{X: 1, Y: 1}
	VectorRight     = Vector{X: 1, Y: 0}
	VectorDownRight = Vector{X: 1, Y: -1}
	VectorDown      = Vector{X: 0, Y: -1}
	VectorDownLeft  = Vector{X: -1, Y: -1}
	VectorLeft      = Vector{X: -1, Y: 0}
	VectorUpLeft    = Vector{X: -1, Y: 1}
)
