package main

import (
	"flag"
	"fmt"
	"slices"
	"strings"
	"time"

	. "github.com/MMielenz/aoc/utils"
)

type instructionType string

const (
	InstructionFrom    instructionType = "from"
	InstructionBetween instructionType = "between"
)

func (t instructionType) IsValid() bool {
	return t == InstructionFrom || t == InstructionBetween
}

type location struct {
	pointCaluclated  bool
	point            Point
	instructionType  instructionType
	fromVector       Vector
	fromPoint        string
	betweenLocations []string
}

func getCords(locations map[string]*location, identifier string) *Point {
	l := locations[identifier]
	if l == nil {
		return nil
	}
	if l.pointCaluclated {
		return &l.point
	}
	var calculatedPoint Point
	if l.instructionType == InstructionFrom {
		p := getCords(locations, l.fromPoint)
		if p == nil {
			return nil
		}
		calculatedPoint = p.Add(l.fromVector)
	} else {
		start := getCords(locations, l.betweenLocations[0])
		end := getCords(locations, l.betweenLocations[1])
		if start == nil || end == nil {
			return nil
		}
		fullVector := start.GetVector(*end)
		betweenVector := Vector{X: fullVector.X / 2, Y: fullVector.Y / 2}
		calculatedPoint = start.Add(betweenVector)
	}
	l.point = calculatedPoint
	l.pointCaluclated = true
	return &calculatedPoint
}

func part1(inputFile string) string {
	lines := ReadLines(inputFile)
	locations := map[string]*location{}

	for _, line := range lines {
		parts := strings.Split(line, " ")
		identifier := parts[0]
		if parts[2] == "at" {
			cords := strings.Split(parts[3], ",")
			locations[identifier] = &location{
				pointCaluclated: true,
				point:           Point{X: ParseInt(cords[0]), Y: ParseInt(cords[1])},
			}
		} else if parts[3] == "from" {
			cords := strings.Split(parts[2], ",")
			vector := Vector{X: ParseInt(cords[0]), Y: ParseInt(cords[1])}
			locations[identifier] = &location{
				instructionType: InstructionFrom,
				fromVector:      vector,
				fromPoint:       parts[4],
			}
		} else {
			locations[identifier] = &location{
				instructionType:  InstructionBetween,
				betweenLocations: []string{parts[3], parts[5]},
			}
		}
	}

	cords := getCords(locations, "SHOVEL")
	return fmt.Sprintf("%d,%d", cords.X, cords.Y)
}

// func getPossibleXCorners(from Point, dir Vector, maxWidht int, maxHeight int) []Point {
// 	newPoint := from.Add(dir)
// 	for newPoint.X
// }

func part2(inputFile string) string {
	lines := ReadLines(inputFile)
	locations := map[string]*location{}

	for _, line := range lines {
		parts := strings.Split(line, " ")
		identifier := parts[0]
		if parts[2] == "at" {
			cords := strings.Split(parts[3], ",")
			locations[identifier] = &location{
				pointCaluclated: true,
				point:           Point{X: ParseInt(cords[0]), Y: ParseInt(cords[1])},
			}
		} else if parts[3] == "from" {
			cords := strings.Split(parts[2], ",")
			vector := Vector{X: ParseInt(cords[0]), Y: ParseInt(cords[1])}
			locations[identifier] = &location{
				instructionType: InstructionFrom,
				fromVector:      vector,
				fromPoint:       parts[4],
			}
		} else {
			locations[identifier] = &location{
				instructionType:  InstructionBetween,
				betweenLocations: []string{parts[3], parts[5]},
			}
		}
	}

	existingPositions := map[Point]bool{}
	var maxWidth int
	var maxHeight int
	for id := range locations {
		cords := getCords(locations, id)
		if cords == nil {
			continue
		}
		c := *cords
		if c.X > maxWidth {
			maxWidth = c.X
		}
		if c.Y > maxHeight {
			maxHeight = c.Y
		}
		existingPositions[c] = true
	}

	// corners := []Vector{VectorUpRight, VectorUpLeft, VectorDownRight, VectorDownLeft}
	for id := range locations {
		current := getCords(locations, id)
		if current == nil {
			continue
		}

		vectors := []Vector{}
		for idOther := range locations {
			if id == idOther {
				continue
			}
			cordsOther := getCords(locations, idOther)
			if cordsOther == nil {
				continue
			}
			vector := current.GetVector(*cordsOther)
			vectors = append(vectors, vector)
			// if Abs(vector.X) == Abs(vector.Y) {
			// 	vectors = append(vectors, vector)
			// }
		}

		if len(vectors) < 4 {
			continue
		}
		fmt.Println(id, current, vectors)

		distancesCoverd := map[int]bool{}
		for _, v := range vectors {
			if !distancesCoverd[Abs(v.X)] && slices.Contains(vectors, v.RotateRight()) && slices.Contains(vectors, v.RotateLeft()) && slices.Contains(vectors, v.RotateLeft()) {
				return fmt.Sprintf("%d,%d", current.X, current.Y)
			}
			// distancesCoverd[Abs(v.X)] = true
		}

		// isX := true
		// for _, corner := range corners {
		// 	if !existingPositions[current.Add(corner)] {
		// 		isX = false
		// 		break
		// 	}
		// }
		// if isX {
		// 	return fmt.Sprintf("%d,%d", current.X, current.Y)
		// }
	}
	return "error"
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

	fmt.Printf("Part 1: %s (%s)\n", resultP1, elapsed)

	start = time.Now()
	resultP2 := part2(inputFile)
	elapsed = time.Since(start)

	// 14772,12303 wrong
	fmt.Printf("Part 2: %s (%s)\n", resultP2, elapsed)
}
