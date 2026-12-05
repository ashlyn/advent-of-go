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
	values := exploreButtonPresses(buttons, 3)

	for key := range values {
		result += key
	}

	return result
}

func solvePart2(input []string) int {
	result := 0

	buttons := strings.Split(input[0], " ")
	values := exploreButtonPresses(buttons, -1)

	for key := range values {
		result += key
	}

	return result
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
	presses int
} 

func exploreButtonPresses(buttons []string, maxPresses int) map[int]bool {
	cache := map[int]bool{}
	cache[0] = true

	queue := []step{}
	for i := range buttons {
		queue = append(queue, step{current: 0, next: buttons[i], presses: 1})
	}

	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		value := pressButton(s.current, s.next)
		if _, ok := cache[value]; !ok && (s.presses <= maxPresses || maxPresses < 0) {
			cache[value] = true
			for i := range buttons {
				queue = append(queue, step{ current: value, next: buttons[i], presses: s.presses + 1})
			}
		}
	}

	return cache
}
