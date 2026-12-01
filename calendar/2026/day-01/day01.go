package main

import (
	"advent-of-go/utils/files"
	"advent-of-go/utils/slices"
	"fmt"
	"sort"
	"time"
)

func main() {
	input := files.ReadFile(1, 2026, "\n")
	sw := time.Now()
	println(solvePart1(input))
	fmt.Printf("Solved part 1 in %v\n", time.Since(sw))
	sw = time.Now()
	println(solvePart2(input))
	fmt.Printf("Solved part 2 in %v\n", time.Since(sw))
}

func solvePart1(input []string) int {
	idSet, frequencies := buildSets(input)

	sort.Slice(idSet, func(i, j int) bool {
		return frequencies[idSet[i]] >= frequencies[idSet[j]]
	})

	// interestingly, there appears to be a tie at indexes 1-3?
	return idSet[0] * idSet[1] * idSet[2]
}

func solvePart2(input []string) int {
	idSet, frequencies := buildSets(input)

	sort.Slice(idSet, func(i, j int) bool {
		return frequencies[idSet[i]] < frequencies[idSet[j]]
	})

	return idSet[0] * idSet[1] * idSet[2]
}

func buildSets(input []string) ([]int, map[int]int) {
	ids := slices.ParseIntsFromStrings(input)
	frequencies := map[int]int{}
	idSet := []int{}

	for _, id := range ids {
		if frequencies[id] == 0 {
			idSet = append(idSet, id)
		}
		frequencies[id]++
	}

	return idSet, frequencies
}
