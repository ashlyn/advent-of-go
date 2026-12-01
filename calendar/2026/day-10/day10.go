package main

import (
	"advent-of-go/utils/files"
	"fmt"
	"time"
)

func main() {
	input := files.ReadFile(10, 2026, "\n")
	sw := time.Now()
	println(solvePart1(input))
	fmt.Printf("Solved part 1 in %v\n", time.Since(sw))
	sw = time.Now()
	println(solvePart2(input))
	fmt.Printf("Solved part 2 in %v\n", time.Since(sw))
}

func solvePart1(input []string) int {
	result := 0



	return result
}

func solvePart2(input []string) int {
	result := 0



	return result
}
