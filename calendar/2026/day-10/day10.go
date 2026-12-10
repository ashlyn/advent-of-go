package main

import (
	"advent-of-go/utils/files"
	"advent-of-go/utils/grid"
	"fmt"
	"strings"
	"time"
)

func main() {
	input := files.ReadFile(10, 2026, "\n\n")
	sw := time.Now()
	println(solvePart1(input))
	fmt.Printf("Solved part 1 in %v\n", time.Since(sw))
	sw = time.Now()
	println(solvePart2(input))
	fmt.Printf("Solved part 2 in %v\n", time.Since(sw))
}

func solvePart1(input []string) int {
	result := 1

	regions := parseRegions(input)
	for _, region := range regions {
		instructions := 0
		for _, robot := range getRobotLocations(region) {
			instructions += shortestPathToShelter(region, robot)
		}
		result *= instructions
	}

	return result
}

func solvePart2(input []string) int {
	result := 0



	return result
}

func parseRegions(input []string) [][]string {
	regions := make([][]string, len(input))
	for i, r := range input {
		regions[i] = strings.Split(r, "\n")
	}
	return regions
}

func getRobotLocations(region []string) []grid.Coords {
	robots := []grid.Coords{}
	for y := 0; y < len(region); y++ {
		for x := 0; x < len(region[y]); x++ {
			if region[y][x] == '@' {
				robots = append(robots, grid.Coords{ X: x, Y: y })
			}
		}
	}
	return robots
}

func shortestPathToShelter(region []string, robot grid.Coords) int {
	distances := map[grid.Coords]int{}
	shelterLocation := grid.Origin

	for y := 0; y < len(region); y++ {
		for x := 0; x < len(region[y]); x++ {
			distances[grid.Coords{ X: x, Y: y }] = -1
		}
	}
	distances[robot] = 0

	queue := []grid.Coords{ robot }
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, next := range getNeighbors(region, current) {
			if region[next.Y][next.X] == 'S' {
				shelterLocation = next
			}

			if distances[next] == -1 {
				distances[next] = distances[current] + 1
				queue = append(queue, next)
			}
		}
	}

	return distances[shelterLocation]
}

func getNeighbors(region []string, c grid.Coords) []grid.Coords {
	neighbors := []grid.Coords{}
	candidates := []grid.Coords{
		{ X: c.X, Y: c.Y + 1 },
		{ X: c.X, Y: c.Y - 1 },
		{ X: c.X + 1, Y: c.Y },
		{ X: c.X - 1, Y: c.Y },
	}
	for _, c := range candidates {
		if isInGrid(c, region) && region[c.Y][c.X] != '#' {
			neighbors = append(neighbors, c)
		}
	}
	return neighbors
}

func isInGrid(coords grid.Coords, grid []string) bool {
	return coords.X >= 0 && coords.Y >= 0 && coords.Y < len(grid) && coords.X < len(grid[coords.Y])
}
