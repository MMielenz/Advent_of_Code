package main

import (
	"flag"
	"fmt"
	"slices"
	"strings"
	"time"

	. "github.com/MMielenz/aoc/utils"
)

type light struct {
	borderDistance int
	neighbors      []int
}

const MaxUint = ^uint(0)
const MaxInt = int(MaxUint >> 1)
const MinInt = -MaxInt - 1

func addNeighbour(lights map[int]*light, from int, to int) {
	if lights[from] == nil {
		lights[from] = &light{borderDistance: -1, neighbors: []int{to}}
	} else if !slices.Contains(lights[from].neighbors, to) {
		lights[from].neighbors = append(lights[from].neighbors, to)
	}
}

func bfs(lights map[int]*light, id int) int {
	visited := make(map[int]bool)
	queue := []int{id}
	depths := []int{0}
	visited[id] = true

	for len(queue) > 0 {
		lightId := queue[0]
		queue = queue[1:]
		depth := depths[0]
		depths = depths[1:]

		if len(lights[lightId].neighbors) < 4 {
			return depth
		}
		for _, neighbor := range lights[lightId].neighbors {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
				depths = append(depths, depth+1)
			}
		}
	}
	return -1
}

func part1(inputFile string) int {
	result := 0
	lines := ReadLines(inputFile)
	lights := map[int]*light{}

	for _, line := range lines {
		parts := strings.Split(line, "-")
		id := ParseInt(parts[0])
		others := strings.Split(parts[1], ",")
		for _, other := range others {
			otherId := ParseInt(other)
			addNeighbour(lights, id, otherId)
			addNeighbour(lights, otherId, id)
		}
	}

	for id := range lights {
		lights[id].borderDistance = bfs(lights, id)
	}

	biggest := MinInt
	for id, l := range lights {
		if l.borderDistance > biggest {
			biggest = l.borderDistance
			result = id
		}
	}

	return result
}

func bfs_p2(lights map[int]*light, id int, searchId int) int {
	visited := make(map[int]bool)
	queue := []int{id}
	depths := []int{0}
	visited[id] = true

	for len(queue) > 0 {
		lightId := queue[0]
		queue = queue[1:]
		depth := depths[0]
		depths = depths[1:]

		if lightId == searchId {
			return depth
		}
		for _, neighbor := range lights[lightId].neighbors {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
				depths = append(depths, depth+1)
			}
		}
	}
	return -1
}

func trilateration(cords map[int]Point, distances map[int]int) Point {
	var uMinList, uMaxList, vMinList, vMaxList []int
	for i := 1; i <= 3; i++ {
		c := cords[i]
		d := distances[i]
		uMinList = append(uMinList, c.X+c.Y-d)
		uMaxList = append(uMaxList, c.X+c.Y+d)
		vMinList = append(vMinList, c.X-c.Y-d)
		vMaxList = append(vMaxList, c.X-c.Y+d)
	}
	uMin := slices.Max(uMinList)
	uMax := slices.Min(uMaxList)
	vMin := slices.Max(vMinList)
	vMax := slices.Min(vMaxList)

	candidates := [][2]int{
		{uMin, vMin},
		{uMin, vMax},
		{uMax, vMin},
		{uMax, vMax},
	}

	for _, uv := range candidates {
		u, v := uv[0], uv[1]
		x := (u + v) / 2
		y := (u - v) / 2

		valid := true
		for i := 1; i <= 3; i++ {
			if Abs(x-cords[i].X)+Abs(y-cords[i].Y) != distances[i] {
				valid = false
				break
			}
		}
		if valid {
			return Point{X: x, Y: y}
		}
	}
	return Point{X: -1, Y: -1}
}

func part2(inputFile string) string {
	lines := ReadLines(inputFile)
	lights := map[int]*light{}

	for _, line := range lines {
		parts := strings.Split(line, "-")
		id := ParseInt(parts[0])
		others := strings.Split(parts[1], ",")
		for _, other := range others {
			otherId := ParseInt(other)
			addNeighbour(lights, id, otherId)
			addNeighbour(lights, otherId, id)
		}
	}

	searchedId := 2026
	knownCords := map[int]Point{
		1: {X: 47, Y: 30},
		2: {X: 29, Y: 59},
		3: {X: 56, Y: 35},
	}
	distances := map[int]int{}
	for id := range knownCords {
		distances[id] = bfs_p2(lights, id, searchedId)
	}

	cords := trilateration(knownCords, distances)
	return fmt.Sprintf("%d,%d", cords.X, cords.Y)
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

	fmt.Printf("Part 2: %s (%s)\n", resultP2, elapsed)
}
