package utils

import (
	"fmt"
	"strconv"
)

func ParseInt(s string) int {
	value, err := strconv.Atoi(s)
	if err != nil {
		fmt.Println("Could not parse: " + s + err.Error())
	}
	return value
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
