package main

import (
	"flag"
	"fmt"
	"slices"
	"time"

	"github.com/MMielenz/aoc/utils"
)

type Appearance struct {
	Id     string
	Amount int
}

func part1(inputFile string) int {
	result := 1
	lines := utils.ReadLines(inputFile)
	appearances := []Appearance{}

	for _, line := range lines {
		newAppearance := true
		for i, appearance := range appearances {
			if appearance.Id == line {
				appearances[i].Amount += 1
				newAppearance = false
				break
			}
		}
		if newAppearance {
			appearances = append(appearances, Appearance{Id: line, Amount: 1})
		}
	}

	slices.SortFunc(appearances, func(a, b Appearance) int {
		return b.Amount - a.Amount
	})

	for i := range 3 {
		result *= utils.ParseInt(appearances[i].Id)
	}

	return result
}

func part2(inputFile string) int {
	result := 1
	lines := utils.ReadLines(inputFile)
	appearances := []Appearance{}

	for _, line := range lines {
		newAppearance := true
		for i, appearance := range appearances {
			if appearance.Id == line {
				appearances[i].Amount += 1
				newAppearance = false
				break
			}
		}
		if newAppearance {
			appearances = append(appearances, Appearance{Id: line, Amount: 1})
		}
	}

	slices.SortFunc(appearances, func(a, b Appearance) int {
		return a.Amount - b.Amount
	})

	for i := range 3 {
		result *= utils.ParseInt(appearances[i].Id)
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
