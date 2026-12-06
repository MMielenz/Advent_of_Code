package main

import (
	"flag"
	"fmt"
	"slices"
	"time"

	. "github.com/MMielenz/aoc/utils"
)

func appendIfNewAndValid(found [][]Point, grid map[Point]rune, points ...Point) [][]Point {
	if len(points) != 4 {
		return found
	}

	for _, p := range points {
		if grid[p] != '#' {
			return found
		}
	}
	for _, square := range found {
		if slices.Contains(square, points[0]) && slices.Contains(square, points[1]) && slices.Contains(square, points[2]) {
			return found
		}
	}
	return append(found, []Point{points[0], points[1], points[2], points[3]})
}

func part1(inputFile string) int {
	lines := ReadLines(inputFile)
	grid, width, height := ParseMap(lines)
	trees := []Point{}
	for y := range height {
		for x := range width {
			p := Point{X: x, Y: y}
			if grid[p] == '#' {
				trees = append(trees, p)
			}
		}
	}

	foundSquares := [][]Point{}
	for _, firstPoint := range trees {
		for _, secondPoint := range trees {
			if firstPoint == secondPoint {
				continue
			}
			vector := firstPoint.GetVector(secondPoint)
			if vector.X != 0 && vector.Y != 0 {
				continue
			}
			thirdPoint := firstPoint.Add(vector.RotateLeft())
			fourthPoint := secondPoint.Add(vector.Rotate180().RotateRight())
			foundSquares = appendIfNewAndValid(foundSquares, grid, firstPoint, secondPoint, thirdPoint, fourthPoint)

			thirdPoint = firstPoint.Add(vector.RotateRight())
			fourthPoint = secondPoint.Add(vector.Rotate180().RotateLeft())
			foundSquares = appendIfNewAndValid(foundSquares, grid, firstPoint, secondPoint, thirdPoint, fourthPoint)
		}
	}

	return len(foundSquares)
}

func part2(inputFile string) int {
	lines := ReadLines(inputFile)
	grid, width, height := ParseMap(lines)
	trees := []Point{}
	for y := range height {
		for x := range width {
			p := Point{X: x, Y: y}
			if grid[p] == '#' {
				trees = append(trees, p)
			}
		}
	}

	foundSquares := [][]Point{}
	for _, firstPoint := range trees {
		for _, secondPoint := range trees {
			if firstPoint == secondPoint {
				continue
			}
			vector := firstPoint.GetVector(secondPoint)
			thirdPoint := firstPoint.Add(vector.RotateLeft())
			fourthPoint := secondPoint.Add(vector.Rotate180().RotateRight())
			foundSquares = appendIfNewAndValid(foundSquares, grid, firstPoint, secondPoint, thirdPoint, fourthPoint)

			thirdPoint = firstPoint.Add(vector.RotateRight())
			fourthPoint = secondPoint.Add(vector.Rotate180().RotateLeft())
			foundSquares = appendIfNewAndValid(foundSquares, grid, firstPoint, secondPoint, thirdPoint, fourthPoint)
		}
	}

	return len(foundSquares)
}

func main() {
	useSample := flag.Bool("sample", false, "Use sample.txt instead of input.txt")
	flag.Parse()

	inputFile := "input.txt"
	if *useSample {
		inputFile = "sample.txt"
	}

	start := time.Now()
	resultP1 := part1(inputFile)
	elapsed := time.Since(start)

	fmt.Printf("Part 1: %d (%s)\n", resultP1, elapsed)

	start = time.Now()
	resultP2 := part2(inputFile)
	elapsed = time.Since(start)

	fmt.Printf("Part 2: %d (%s)\n", resultP2, elapsed)
}
