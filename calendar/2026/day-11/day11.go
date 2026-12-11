package main

import (
	"advent-of-go/utils/files"
	"fmt"
	"regexp"
	"strconv"
	"time"
)

func main() {
	input := files.ReadFile(11, 2026, "\n")
	sw := time.Now()
	println(solvePart1(input))
	fmt.Printf("Solved part 1 in %v\n", time.Since(sw))
	sw = time.Now()
	println(solvePart2(input))
	fmt.Printf("Solved part 2 in %v\n", time.Since(sw))
}

func solvePart1(input []string) int {
	acc := 2026
	for _, line := range input {
		i := parseInstruction(line)
		acc = applyInstruction(i, acc)
	}

	return acc
}

func solvePart2(input []string) int {
	result := 0



	return result
}

type operatorType int
const (
	greaterThan operatorType = iota
	lessThan
	add
	subtract
)

type instruction struct {
	operator operatorType
	operand1 *int
	operand2 *int
	condition *conditional
}

type conditional struct {
	operator operatorType
	value int
}

func parseInstruction(line string) instruction {
	basicPattern := regexp.MustCompile(`acc = (acc|-?[0-9]+) ([+-]) (acc|-?[0-9]+)`)
	conditionalPattern := regexp.MustCompile(`if acc ([<>]) (-?[0-9]+)`)

	basicMatches := basicPattern.FindStringSubmatch(line)
	conditionalMatches := conditionalPattern.FindStringSubmatch(line)

	i := instruction{}
	if basicMatches[1] != "acc" {
		v, _ := strconv.Atoi(basicMatches[1])
		i.operand1 = &v
	}
	if basicMatches[3] != "acc" {
		v, _ := strconv.Atoi(basicMatches[3])
		i.operand2 = &v
	}

	switch basicMatches[2] {
	case "+":
		i.operator = add
	case "-":
		i.operator = subtract
	}

	if len(conditionalMatches) > 0 {
		v, _ := strconv.Atoi(conditionalMatches[2])
		c := conditional{ value: v }
		switch conditionalMatches[1] {
		case ">":
			c.operator = greaterThan
		case "<":
			c.operator = lessThan
		}
		i.condition = &c
	}

	return i
}

func applyInstruction(i instruction, acc int) int {
	if shouldApplyInstruction(i, acc) {
		if i.operator == add && i.operand1 != nil {
			return acc + *i.operand1
		} else if i.operator == add && i.operand2 != nil {
			return acc + *i.operand2
		} else if i.operand1 != nil {
			return *i.operand1 - acc
		} else {
			return acc - *i.operand2
		}
	}
	return acc
}

func shouldApplyInstruction(i instruction, acc int) bool {
	if i.condition != nil {
		if i.condition.operator == greaterThan && acc > i.condition.value {
			return true
		}
		if i.condition.operator == lessThan && acc < i.condition.value {
			return true
		}
		return false
	}
	return true
}
