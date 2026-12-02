package main

import (
	"advent-of-go/utils/circulararray"
	"advent-of-go/utils/files"
	"advent-of-go/utils/str"
	"fmt"
	"strings"
	"time"
)

func main() {
	input := files.ReadFile(2, 2026, "\n")
	sw := time.Now()
	println(solvePart1(input))
	fmt.Printf("Solved part 1 in %v\n", time.Since(sw))
	sw = time.Now()
	println(solvePart2(input))
	fmt.Printf("Solved part 2 in %v\n", time.Since(sw))
}

func solvePart1(input []string) int {
	pattern := "roygbv"
	program := input[0]
	return traverse(program, pattern)
}

func solvePart2(input []string) int {
	pattern := "roygbv"
	program := getLongestProgram(input[0], pattern)
	return traverse(program, pattern)
}

func traverse(program string, pattern string) int {
	travelled := 0
	current := 0
	length := len(pattern)

	for i := 0; i < len(program); i++ {
		steps := stepsTo(program[i], pattern, travelled)
		travelled += steps
		current = circulararray.CircularIndex(current, steps, length)
	}

	return travelled
}

func stepsTo(destination byte, pattern string, current int) int {
	steps := 1
	i := current + 1;
	for pattern[i%len(pattern)] != destination {
		i++
		steps++
	}
	return steps
}

func getLongestProgram(program string, pattern string) string {
	sortedPattern := pattern[0:1] + str.Reverse(pattern[1:])
	longestPattern := ""
	for i := 0; i < len(sortedPattern); i++ {
		current, _ := str.CharAt(sortedPattern, i)
		count := strings.Count(program, current)
		longestPattern += strings.Repeat(current, count)
	}
	return longestPattern
}
