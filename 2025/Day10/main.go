package main

import (
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/MMielenz/aoc/utils"
)

type State struct {
	ToggleLights []int
}

func stripParantheses(element string) string {
	return element[1 : len(element)-1]
}

func part1(inputFile string) int {
	result := 0
	lines := utils.ReadLines(inputFile)

	for _, line := range lines {
		elements := strings.Split(line, " ")

		finalLightDiagramString := stripParantheses(elements[0])
		finalLightDiagram := make([]bool, len(finalLightDiagramString))
		for i, light := range finalLightDiagramString {
			if light == '#' {
				finalLightDiagram[i] = true
			}
		}

		fmt.Println(finalLightDiagram)
	}

	return result
}

func part2(inputFile string) int {
	result := 0
	// lines := utils.ReadLines(inputFile)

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
