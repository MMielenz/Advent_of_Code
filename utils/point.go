package utils

type Point struct {
	X, Y int
}

type Vector struct {
	X, Y int
}

// Returns a map of the elements, the width and the height
func ParseMap(lines []string) (map[Point]rune, int, int) {
	grid := make(map[Point]rune)
	for lineNumber, line := range lines {
		for x, ch := range line {
			grid[Point{X: x, Y: len(lines) - lineNumber}] = ch
		}
	}
	return grid, len(lines[0]), len(lines)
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
	VectorUp    = Vector{X: 0, Y: 1}
	VectorDown  = Vector{X: 0, Y: -1}
	VectorLeft  = Vector{X: -1, Y: 0}
	VectorRight = Vector{X: 1, Y: 0}
)
