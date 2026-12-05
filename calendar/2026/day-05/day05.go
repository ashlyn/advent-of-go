package main

import (
	"advent-of-go/utils/files"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func main() {
	input := files.ReadFile(5, 2026, "\n")
	sw := time.Now()
	println(solvePart1(input))
	fmt.Printf("Solved part 1 in %v\n", time.Since(sw))
	sw = time.Now()
	println(solvePart2(input))
	fmt.Printf("Solved part 2 in %v\n", time.Since(sw))
}

func solvePart1(input []string) int {
	result := 0

	buttons := strings.Split(input[0], " ")

	uniqueValues := map[int]bool{}
	uniqueValues[0] = true
	sequences := [][]string{{}}
	for i := 0; i < len(buttons); i++ {
		sequences = append(sequences, []string{buttons[i]})
		for j := 0; j < len(buttons); j++ {
			sequences = append(sequences, []string{buttons[i], buttons[j]})
			for k := 0; k < len(buttons); k++ {
				sequences = append(sequences, []string{buttons[i], buttons[j], buttons[k]})
			}
		}
	}

	for i := 0; i < len(sequences); i++ {
		value := pressButtons(0, sequences[i])
		if _, found := uniqueValues[value]; !found {
			result += value
			uniqueValues[value] = true
		}
	}

	return result
}

func solvePart2(input []string) int {
	result := 0

	buttons := strings.Split(input[0], " ")
	values := spam(buttons)

	for key := range values {
		result += key
	}

	return result
}

func pressButtons(currentValue int, buttons []string) int {
	value := currentValue
	for i := range buttons {
		value = pressButton(value, buttons[i])
	}
	return value
}

func pressButton(currentValue int, button string) int {
	appendPattern := regexp.MustCompile(`\[([0-9]+)\]`)
	multiplyPattern := regexp.MustCompile(`\[\*([0-9]+)\]`)
	dividePattern := regexp.MustCompile(`\[\/([0-9]+)\]`)
	replacePattern := regexp.MustCompile(`\[([0-9]+)->([0-9]+)\]`)

	newValue := currentValue

	if button == "[oct]" {
		newValue, _ = strconv.Atoi(fmt.Sprintf("%o", currentValue))
	} else if button == "[bksp]" {
		asString := fmt.Sprintf("%d", currentValue)
		newValue, _ = strconv.Atoi(asString[0:len(asString)-1])
	} else if append := appendPattern.FindStringSubmatch(button); len(append) > 1 {
		newValue, _ = strconv.Atoi(fmt.Sprintf("%d%s", currentValue, append[1]))
	} else if multiply := multiplyPattern.FindStringSubmatch(button); len(multiply) > 1 {
		multiplyBy, _ := strconv.Atoi(multiply[1])
		newValue = currentValue * multiplyBy
	} else if divide := dividePattern.FindStringSubmatch(button); len(divide) > 1 {
		divideBy, _ := strconv.Atoi(divide[1])
		newValue = currentValue / divideBy
	} else if replace := replacePattern.FindStringSubmatch(button); len(replace) > 2 {
		newValue, _ = strconv.Atoi(strings.ReplaceAll(fmt.Sprintf("%v", currentValue), replace[1], replace[2]))
	}

	if len(fmt.Sprintf("%d", newValue)) > 4 {
		return currentValue
	}

	return newValue
}

type step struct {
	current int
	next string
} 

func spam(buttons []string) map[int]bool {
	cache := map[int]bool{}
	cache[0] = true

	queue := []step{}
	for i := range buttons {
		queue = append(queue, step{current: 0, next: buttons[i]})
	}

	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		value := pressButton(s.current, s.next)
		if _, ok := cache[value]; !ok {
			cache[value] = true
			for i := range buttons {
				queue = append(queue, step{ current: value, next: buttons[i]})
			}
		}
	}

	return cache
}
