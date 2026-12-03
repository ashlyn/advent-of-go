package main

import (
	"advent-of-go/utils/files"
	"fmt"
	"strings"
	"time"
)

func main() {
	input := files.ReadFile(3, 2026, "\n")
	sw := time.Now()
	println(solvePart1(input))
	fmt.Printf("Solved part 1 in %v\n", time.Since(sw))
	sw = time.Now()
	println(solvePart2(input))
	fmt.Printf("Solved part 2 in %v\n", time.Since(sw))
}

func solvePart1(input []string) int {
	result := 0

	for y := 0; y < len(input) - 1; y++ {
		row := input[y]
		if strings.Count(row, "#") < 2 {
			continue
		}
		for x := 0; x < len(row) - 1; x++ {
			if row[x] == '#' {
				for nextX := x + 1; nextX < len(row); nextX++ {
					if row[nextX] == '#' {
						delta := nextX - x
						if (y + delta) < len(input) && input[y + delta][nextX] == '#' && input[y + delta][x] == '#' {
							result++
						}
					}
				}
			}
		}
	}

	return result
}

func solvePart2(input []string) int {
	result := 0



	return result
}
