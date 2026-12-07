package main

import (
	"advent-of-go/utils/files"
	"advent-of-go/utils/grid"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func main() {
	input := files.ReadFile(7, 2026, "\n")
	sw := time.Now()
	println(solvePart1(input))
	fmt.Printf("Solved part 1 in %v\n", time.Since(sw))
	sw = time.Now()
	println(solvePart2(input))
	fmt.Printf("Solved part 2 in %v\n", time.Since(sw))
}

func solvePart1(input []string) string {
	instructions := map[string]*instruction{}
	for _, line := range input {
		label, i := parseInstruction(line)
		instructions[label] = i
	}

	return findCoordsForLabel(instructions, "SHOVEL").ToString()
}

func solvePart2(input []string) int {
	result := 0



	return result
}

type relativeInstruction struct {
	relativeTo string
	transformation grid.Coords
}
type instruction struct {
	absolute *grid.Coords
	relative *relativeInstruction
	between [2]string
}

func parseInstruction(line string) (string, *instruction) {
	absolutePattern := regexp.MustCompile(`([A-Z]+) is at (-?\d+),(-?\d+)`)
	relativePattern := regexp.MustCompile(`([A-Z]+) is ([-+]\d+),([-+]\d+) from ([A-Z]+)`)
	betweenPattern := regexp.MustCompile(`([A-Z]+) is between ([A-Z]+) and ([A-Z]+)`)

	if matches := absolutePattern.FindStringSubmatch(line); len(matches) > 0 {
		x, _ := strconv.Atoi(matches[2])
		y, _ := strconv.Atoi(matches[3])
		return matches[1], &instruction{ absolute: &grid.Coords{ X: x, Y: y } }
	}

	if matches := relativePattern.FindStringSubmatch(line); len(matches) > 0 {
		x, _ := strconv.Atoi(strings.ReplaceAll(matches[2], "+", ""))
		y, _ := strconv.Atoi(strings.ReplaceAll(matches[3], "+", ""))
		return matches[1], &instruction{
			absolute: nil,
			relative: &relativeInstruction{
				relativeTo: matches[4],
				transformation: grid.Coords{ X: x, Y: y },
			},
		}
	}

	if matches := betweenPattern.FindStringSubmatch(line); len(matches) > 0 {
		return matches[1], &instruction{ absolute: nil, relative: nil, between: [2]string { matches[2], matches[3] } }
	}

	return "", nil
}

func findCoordsForLabel(instructions map[string]*instruction, label string) grid.Coords {
	inst := instructions[label]
	if inst.absolute != nil {
		return *inst.absolute
	}

	if inst.relative != nil {
		relativeTo := findCoordsForLabel(instructions, inst.relative.relativeTo)
		p := relativeTo.Transform(inst.relative.transformation)
		inst.absolute = &p
		return *inst.absolute
	}

	a, b := findCoordsForLabel(instructions, inst.between[0]), findCoordsForLabel(instructions, inst.between[1])
	p := grid.FindMidpoint(a, b)
	inst.absolute = &p
	return *inst.absolute
}
