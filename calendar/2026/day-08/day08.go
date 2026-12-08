package main

import (
	"advent-of-go/utils/files"
	"advent-of-go/utils/str"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func main() {
	input := files.ReadFile(8, 2026, "\n")
	sw := time.Now()
	println(solvePart1(input))
	fmt.Printf("Solved part 1 in %v\n", time.Since(sw))
	sw = time.Now()
	println(solvePart2(input))
	fmt.Printf("Solved part 2 in %v\n", time.Since(sw))
}

func solvePart1(input []string) string {
	seed := strings.Split(input[0], ": ")[1]
	startAtIndex, _ := strconv.Atoi(strings.Split(input[1], ": ")[1])
	startAtIndex-- // adjust so that it's zero-indexed
	length, _ := strconv.Atoi(strings.Split(input[2], ": ")[1])

	totalLengthNeeded := startAtIndex + length
	currentString := seed

	i := 0
	for len(currentString) < totalLengthNeeded {
		currentString += str.Reverse(currentString[i:i+i+1])
		i++
	}

	return currentString[startAtIndex:startAtIndex + length]
}

func solvePart2(input []string) string {
	return ""
}
