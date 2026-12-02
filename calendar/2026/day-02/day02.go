package main

import (
	"advent-of-go/utils/circulararray"
	"advent-of-go/utils/files"
	"fmt"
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

	fmt.Println(traverse("obbvb", pattern))
	fmt.Println(traverse("roygbv", pattern))
	fmt.Println(traverse("vbgyor", pattern))
	fmt.Println(traverse("vvvvvv", pattern))
	
	return traverse(program, pattern)
}

func solvePart2(input []string) int {
	result := 0



	return result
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
