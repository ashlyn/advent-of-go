package main

import (
	"advent-of-go/utils/files"
	"advent-of-go/utils/str"
	"fmt"
	"strings"
	"time"
)

func main() {
	input := files.ReadFile(4, 2026, "\n")
	sw := time.Now()
	println(solvePart1(input))
	fmt.Printf("Solved part 1 in %v\n", time.Since(sw))
	sw = time.Now()
	println(solvePart2(input))
	fmt.Printf("Solved part 2 in %v\n", time.Since(sw))
}

func solvePart1(input []string) int {
	result := 0

	for i := 0; i < len(input); i++ {
		result += findShortestRepeat(input[i])
	}

	return result
}

func solvePart2(input []string) int {
	return findShortestRepeat(strings.Join(input, ""))
}

func findShortestRepeat(barcode string) int {
	for l := 1; l <= len(barcode); l++ {
		if repeatsAt(barcode, l) {
			return l
		}
	}
	return 0
}

func repeatsAt(barcode string, length int) bool {
	chunks := str.Chunk(barcode, length)
	if len(chunks) == 1 {
		return true
	}

	for place := 0; place < length; place++ {
		target := chunks[0][place]
		for chunk := 1; chunk < len(chunks); chunk++ {
			if place < len(chunks[chunk]) {
				current := chunks[chunk][place]
				if target == '?' {
					target = current
				}
				if current != '?' && target != current {
					return false
				}
			}
		}
	}

	return true
}
