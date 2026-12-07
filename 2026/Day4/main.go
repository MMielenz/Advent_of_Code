package main

import (
	"flag"
	"fmt"
	"slices"
	"strings"
	"time"

	. "github.com/MMielenz/aoc/utils"
)

func part1(inputFile string) int {
	result := 0
	lines := ReadLines(inputFile)

	for _, line := range lines {
		colorsContained := []rune{}
		barcode := make(map[int]rune)
		for i, c := range line {
			if c == '?' {
				continue
			}
			barcode[i] = c
			if !slices.Contains(colorsContained, c) {
				colorsContained = append(colorsContained, c)
			}
		}
		if len(colorsContained) <= 1 {
			result++
			continue
		}

		for instructionLength := len(colorsContained); instructionLength <= len(line); instructionLength++ {
			valid := true

			for index, c := range barcode {
				indexInInstruction := index % instructionLength
				for i := 0; i*instructionLength+indexInInstruction < len(line); i++ {
					barIndexToCheck := i*instructionLength + indexInInstruction
					bar := barcode[barIndexToCheck]
					if bar != c && bar != 0 {
						valid = false
						break
					}
				}
				if !valid {
					break
				}
			}

			if valid {
				result += instructionLength
				break
			}
		}
	}

	return result
}

func part2(inputFile string) int {
	result := 0
	lines := ReadLines(inputFile)
	line := strings.Join(lines, "")

	colorsContained := []rune{}
	barcode := make(map[int]rune)
	for i, c := range line {
		if c == '?' {
			continue
		}
		barcode[i] = c
		if !slices.Contains(colorsContained, c) {
			colorsContained = append(colorsContained, c)
		}
	}
	if len(colorsContained) <= 1 {
		return 1
	}

	for instructionLength := len(colorsContained); instructionLength <= len(line); instructionLength++ {
		valid := true

		for index, c := range barcode {
			indexInInstruction := index % instructionLength
			for i := 0; i*instructionLength+indexInInstruction < len(line); i++ {
				barIndexToCheck := i*instructionLength + indexInInstruction
				bar := barcode[barIndexToCheck]
				if bar != c && bar != 0 {
					valid = false
					break
				}
			}
			if !valid {
				break
			}
		}

		if valid {
			result += instructionLength
			break
		}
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
