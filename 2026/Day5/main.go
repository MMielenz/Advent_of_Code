package main

import (
	"flag"
	"fmt"
	"strconv"
	"strings"
	"time"

	. "github.com/MMielenz/aoc/utils"
)

type button struct {
	value1, value2 int
	function       func(current int, value1 int, value2 int) int
}

func appendValue(current int, value1 int, _ int) int {
	if current == 0 {
		return value1
	}
	return ParseInt(strconv.Itoa(current) + strconv.Itoa(value1))
}

func muliplyValue(current int, value1 int, _ int) int {
	return current * value1
}

func divideValue(current int, value1 int, _ int) int {
	return current / value1
}

func replaceValue(current int, value1 int, value2 int) int {
	return ParseInt(strings.Replace(strconv.Itoa(current), strconv.Itoa(value1), strconv.Itoa(value2), -1))
}

func octValue(current int, _1 int, _2 int) int {
	return ParseInt(strconv.FormatInt(int64(current), 8))
}

func bkspValue(current int, _1 int, _2 int) int {
	currentString := strconv.Itoa(current)
	if len(currentString) == 1 {
		return 0
	}
	return ParseInt(currentString[:len(currentString)-1])
}

func part1(inputFile string) int {
	result := 0
	lines := ReadLines(inputFile)
	buttonsString := strings.Split(lines[0], " ")
	buttons := []button{}
	for _, b := range buttonsString {
		stripped := b[1 : len(b)-1]
		var value1, value2 int
		var f func(current int, value1 int, value2 int) int
		if len(stripped) == 1 {
			value1 = ParseInt(stripped)
			f = appendValue
		} else if stripped[:1] == "*" {
			value1 = ParseInt(stripped[1:])
			f = muliplyValue
		} else if stripped[:1] == "/" {
			value1 = ParseInt(stripped[1:])
			f = divideValue
		} else if stripped[1:3] == "->" {
			value1 = ParseInt(stripped[:1])
			value2 = ParseInt(stripped[3:])
			f = replaceValue
		} else if stripped == "oct" {
			f = octValue
		} else {
			f = bkspValue
		}
		buttons = append(buttons, button{value1: value1, value2: value2, function: f})

	}

	values := map[int]bool{}
	for _, b1 := range buttons {
		b1Value := b1.function(0, b1.value1, b1.value2)
		values[b1Value] = true
		for _, b2 := range buttons {
			b2Value := b2.function(b1Value, b2.value1, b2.value2)
			values[b2Value] = true
			for _, b3 := range buttons {
				b3Value := b3.function(b2Value, b3.value1, b3.value2)
				values[b3Value] = true
			}
		}
	}

	for v := range values {
		result += v
	}

	return result
}

func part2(inputFile string) int {
	result := 0
	lines := ReadLines(inputFile)
	buttonsString := strings.Split(lines[0], " ")
	buttons := []button{}
	for _, b := range buttonsString {
		stripped := b[1 : len(b)-1]
		var value1, value2 int
		var f func(current int, value1 int, value2 int) int
		if len(stripped) == 1 {
			value1 = ParseInt(stripped)
			f = appendValue
		} else if stripped[:1] == "*" {
			value1 = ParseInt(stripped[1:])
			f = muliplyValue
		} else if stripped[:1] == "/" {
			value1 = ParseInt(stripped[1:])
			f = divideValue
		} else if stripped[1:3] == "->" {
			value1 = ParseInt(stripped[:1])
			value2 = ParseInt(stripped[3:])
			f = replaceValue
		} else if stripped == "oct" {
			f = octValue
		} else {
			f = bkspValue
		}
		buttons = append(buttons, button{value1: value1, value2: value2, function: f})

	}

	values := map[int]bool{}
	queue := []int{0}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, b := range buttons {
			buttonValue := b.function(current, b.value1, b.value2)
			if buttonValue < 10_000 && !values[buttonValue] {
				values[buttonValue] = true
				queue = append(queue, buttonValue)
			}
		}
	}

	for v := range values {
		if v >= 10_000 {
			fmt.Println(v)
		}
		result += v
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
