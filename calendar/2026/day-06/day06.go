package main

import (
	"advent-of-go/utils/files"
	"advent-of-go/utils/sets"
	"fmt"
	"slices"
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

func solvePart1(input []string) int {
	result := 0

	adjacencyList := parseAdjacencyList(input)
	fmt.Println(bfs(adjacencyList))

	return result
}

func solvePart2(input []string) int {
	result := 0



	return result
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

func bfs(adjacencyList map[string][]string) string {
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
