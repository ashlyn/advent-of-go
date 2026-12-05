package main

import (
	"advent-of-go/utils/files"
	"fmt"
	"regexp"
	defaultSlices "slices"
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

	values := []int{0}
	uniqueValues := map[int]string{}
	uniqueValues[0] = "no buttons"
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
			uniqueValues[value] = strings.Join(sequences[i], "")
			values = append(values, value)
		}
	}

	defaultSlices.Sort(values)
	for i := 0; i < len(values); i++ {
		fmt.Printf("%d: %s\n", values[i], uniqueValues[values[i]])
	}

	return result
}

func solvePart2(input []string) int {
	result := 0

	return result
}

func pressButtons(currentValue int, buttons []string) int {
	value := currentValue
	for i := 0; i < len(buttons); i++ {
		value = pressButton(value, buttons[i])
	}
	return value
}

func pressButton(currentValue int, button string) int {
	appendPattern := regexp.MustCompile(`\[([0-9]+)\]`)
	multiplyPattern := regexp.MustCompile(`\[\*([0-9]+)\]`)
	dividePattern := regexp.MustCompile(`\[\/([0-9]+)\]`)
	replacePattern := regexp.MustCompile(`\[([0-9]+)->([0-9]+)\]`)

	if button == "[oct]" {
		newValue, _ := strconv.Atoi(fmt.Sprintf("%o", currentValue))
		return newValue
	} else if button == "[bksp]" {
		asString := fmt.Sprintf("%v", currentValue)
		newValue, _ := strconv.Atoi(asString[0:len(asString)-1])
		return newValue
	} else if append := appendPattern.FindStringSubmatch(button); len(append) > 1 {
		newValue, _ := strconv.Atoi(fmt.Sprintf("%v%s", currentValue, append[1]))
		return newValue
	} else if multiply := multiplyPattern.FindStringSubmatch(button); len(multiply) > 1 {
		multiplyBy, _ := strconv.Atoi(multiply[1])
		return currentValue * multiplyBy
	} else if divide := dividePattern.FindStringSubmatch(button); len(divide) > 1 {
		divideBy, _ := strconv.Atoi(divide[1])
		return currentValue / divideBy
	} else if replace := replacePattern.FindStringSubmatch(button); len(replace) > 2 {
		newValue, _ := strconv.Atoi(strings.ReplaceAll(fmt.Sprintf("%v", currentValue), replace[1], replace[2]))
		return newValue
	}

	return currentValue
}
