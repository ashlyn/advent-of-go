package main

import (
	"advent-of-go/utils/files"
	"advent-of-go/utils/grid"
	"advent-of-go/utils/sets"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
)

func main() {
	input := files.ReadFile(6, 2026, "\n")
	sw := time.Now()
	println(solvePart1(input))
	fmt.Printf("Solved part 1 in %v\n", time.Since(sw))
	sw = time.Now()
	println(solvePart2(input))
	fmt.Printf("Solved part 2 in %v\n", time.Since(sw))
}

func solvePart1(input []string) string {
	adjacencyList := parseAdjacencyList(input)
	return bfsExploreToCenter(adjacencyList)
}

func solvePart2(input []string) string {
	adjacencyList := parseAdjacencyList(input)
	lightsGrid := buildGrid(adjacencyList)

	pointToFind := "2026"
	knownPoints := map[string]grid.Coords {
		"1": { X: 47, Y: 30 },
		"2": { X: 29, Y: 59 },
		"3": { X: 56, Y: 35 },
	}

	// pointToFind := "7"
	// knownPoints := map[string]grid.Coords {
	// 	"1": { X: 11, Y: 20 },
	// 	"2": { X: 10, Y: 22 },
	// 	"3": { X: 12, Y: 20 },
	// }

	orientations := [][][]string {
		lightsGrid,
		grid.Rotate90(lightsGrid),
		grid.Rotate180(lightsGrid),
		grid.Rotate270(lightsGrid),
		grid.FlipHorizontal(lightsGrid),
		grid.Rotate90(grid.FlipHorizontal(lightsGrid)),
		grid.Rotate180(grid.FlipHorizontal(lightsGrid)),
		grid.Rotate270(grid.FlipHorizontal(lightsGrid)),
	}

	for _, g := range orientations {
		t := getTransformationToRealSpace(g, knownPoints)
		if t != nil {
			p := toCoordinateMap(g)[pointToFind]
			return grid.Coords { X: p.X + t.X, Y: p.Y + t.Y }.ToString()
		}
	}
	
	return "No correct orientation identified"
}

func parseAdjacencyList(input []string) map[string][]string {
	adjacencyList := map[string][]string{}
	for _, line := range input {
		parts := strings.Split(line, "-")
		adjacencyList[parts[0]] = strings.Split(parts[1], ",")
	}
	for key, values := range adjacencyList {
		for _, v := range values {
			if !slices.Contains(adjacencyList[v], key) {
				adjacencyList[v] = append(adjacencyList[v], key)
			}
		}
	}
	return adjacencyList
}

func bfsExploreToCenter(adjacencyList map[string][]string) string {
	visited := sets.New()
	queue := []string{}

	for key, values := range adjacencyList {
		if len(values) == 2 {
			queue = append(queue, key)
		}
	}

	length := len(adjacencyList)

	for len(queue) > 0 && visited.Size() < length - 1 {
		current := queue[0]
		queue = queue[1:]
		if visited.Has(current) {
			continue
		}
		visited.Add(current)
		for _, next := range adjacencyList[current] {
			if !visited.Has(next) {
				queue = append(queue, next)
			}
		}
	}

	for key := range adjacencyList {
		if !visited.Has(key) {
			return key
		}
	}

	return ""
}

func getCorners(adjacencyList map[string][]string) []string {
	corners := make([]string, 4)
	i := 0
	for key, values := range adjacencyList {
		if len(values) == 2 {
			corners[i] = key
			i++
		}
	}
	return corners
}

func calculateDistancesFrom(adjacencyList map[string][]string, from string) map[string]int {
	distances := map[string]int{}

	for key := range adjacencyList {
		distances[key] = -1
	}
	distances[from] = 0

	queue := []string{ from }

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, next := range adjacencyList[current] {
			if distances[next] == -1 {
				distances[next] = distances[current] + 1
				queue = append(queue, next)
			}
		}
	}

	return distances
}

func buildGrid(adjacencyList map[string][]string) [][]string {
	corners := getCorners(adjacencyList)
	fromTopLeft := calculateDistancesFrom(adjacencyList, corners[0])
	topRight := corners[1]
	if fromTopLeft[corners[1]] > fromTopLeft[corners[2]] {
		topRight = corners[2]
	}
	fromTopRight := calculateDistancesFrom(adjacencyList, topRight)

	summedDistances := map[int][]string{}
	for id, d := range fromTopLeft {
		sum := d + fromTopRight[id]
		if _, ok := summedDistances[sum]; !ok {
			summedDistances[sum] = []string{}
		}
		summedDistances[sum] = append(summedDistances[sum], id)
	}

	allDistances := make([]int, len(summedDistances))
	i := 0
	for d := range summedDistances {
		allDistances[i] = d
		i++
	}
	slices.Sort(allDistances)

	grid := make([][]string, len(allDistances))
	for row, d := range allDistances {
		sort.Slice(summedDistances[d], func(i, j int) bool {
			return fromTopLeft[summedDistances[d][i]] < fromTopLeft[summedDistances[d][j]]
		})
		grid[row] = summedDistances[d]
	}

	return grid
}

func toCoordinateMap(lightsGrid [][]string) map[string]grid.Coords {
	c := map[string]grid.Coords{}
	for y := range lightsGrid {
		for x := range lightsGrid {
			c[lightsGrid[y][x]] = grid.Coords{ X: x, Y: y }
		}
	}
	return c
}

func getTransformationToRealSpace(lightsGrid [][]string, knownPoints map[string]grid.Coords) *grid.Coords {
	transformations := make([]grid.Coords, len(knownPoints))
	c := toCoordinateMap(lightsGrid)
	i := 0
	for id, p := range knownPoints {
		relativeP := c[id]
		t := grid.Coords { X: p.X - relativeP.X, Y: p.Y - relativeP.Y }
		transformations[i] = t
		i++
	}

	for _, t := range transformations[1:] {
		if transformations[0] != t {
			return nil
		}
	}
	return &transformations[0]
}
