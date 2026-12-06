package main

import (
	"flag"
	"fmt"
	"time"

	"github.com/MMielenz/aoc/utils"
)

var colors = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}
var colorCount = len(colors)

func getDistance(from rune, to rune) int {
	if from == to {
		return colorCount
	}

	fromPos := colors[from]
	toPos := colors[to]
	if toPos > fromPos {
		return toPos - fromPos
	} else {
		return colorCount + toPos - fromPos
	}
}

func part1(inputFile string) int {
	result := 0
	lines := utils.ReadLines(inputFile)

	currentColor := 'r'
	for _, c := range lines[0] {
		result += getDistance(currentColor, c)
		currentColor = c
	}
	return result
}

type ColorAppearance struct {
	Color rune
	Count int
}

func part2(inputFile string) int {
	result := 0
	lines := utils.ReadLines(inputFile)
	colorAppearances := []ColorAppearance{
		{Color: 'r', Count: 0},
		{Color: 'o', Count: 0},
		{Color: 'y', Count: 0},
		{Color: 'g', Count: 0},
		{Color: 'b', Count: 0},
		{Color: 'v', Count: 0},
	}
	for _, c := range lines[0] {
		colorAppearances[colors[c]].Count++
	}

	currentColor := 'r'
	for true {
		largestDistanceColor := ' '
		largestDistance := 0
		for j := 0; j < colorCount; j++ {
			if colorAppearances[j].Count == 0 {
				continue
			}
			distance := getDistance(currentColor, colorAppearances[j].Color)
			if distance > largestDistance || distance == largestDistance && colorAppearances[j].Count > colorAppearances[largestDistanceColor].Count {
				largestDistance = distance
				largestDistanceColor = colorAppearances[j].Color
			}
		}
		if largestDistanceColor == ' ' {
			break
		}
		if largestDistanceColor == currentColor {
			result += colorAppearances[colors[largestDistanceColor]].Count * largestDistance
			colorAppearances[colors[largestDistanceColor]].Count = 0

		} else {
			result += largestDistance
			colorAppearances[colors[largestDistanceColor]].Count--
		}
		currentColor = largestDistanceColor
	}

	return result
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
