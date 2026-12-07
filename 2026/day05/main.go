// Advent of Code 2026, Day 5: https://adventofcode.com/2026/day/5
package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/jamieyoung5/advent-of-code/internal/aoc"
)

type buttonModifier func(disp int) int

func main() {
	aoc.Solve(part1, part2)
}

func part1(input string) int {
	input = aoc.Lines(input)[0]
	inputs := strings.Split(input, " ")

	return sumOfCombinations(inputs, 3)
}

func part2(input string) int {
	input = aoc.Lines(input)[0]
	inputs := strings.Split(input, " ")

	return sumOfCombinations(inputs, math.MaxInt)
}

func sumOfCombinations(inputs []string, limit int) int {
	displayedNumbers := map[int]struct{}{
		0: {},
	}
	freshNumbers := []int{0}

	buttons := make([]buttonModifier, len(inputs))
	for i, b := range inputs {
		buttons[i] = parse(b)
	}

	for range limit {
		if len(freshNumbers) == 0 {
			break
		}
		freshNumbers = calculateCombinations(buttons, freshNumbers, displayedNumbers)
	}

	total := 0
	for displayed := range displayedNumbers {
		total += displayed
	}

	return total
}

func calculateCombinations(inputs []buttonModifier, nums []int, disp map[int]struct{}) []int {
	comb := make([]int, 0)

	for _, press := range inputs {
		for _, n := range nums {
			res := press(n)
			if res >= 10000 {
				continue
			}

			if _, ok := disp[res]; !ok {
				comb = append(comb, res)
				disp[res] = struct{}{}
			}
		}
	}

	return comb
}

func parse(button string) buttonModifier {

	button = strings.Trim(button, "[]")

	if len(button) == 1 && isNumber(button[0]) {
		num := int(button[0] - '0')
		return appModifier(num)
	}

	switch button[0] {
	case '*':
		buttonInt := aoc.Atoi(button[1:])
		return multModifier(buttonInt)
	case '/':
		buttonInt := aoc.Atoi(button[1:])
		return divModifier(buttonInt)
	case 'o':
		return octModifier()
	case 'b':
		return bksModifier()
	}

	oldStr, newStr, ok := strings.Cut(button, "->")
	if ok {
		return repModifier(oldStr, newStr)
	}

	return defModifier
}

func appModifier(num int) buttonModifier {
	return func(disp int) int {
		if disp == 0 {
			return num
		}

		if disp < 0 {
			return disp*10 - num
		}

		return disp*10 + num
	}
}

func multModifier(button int) buttonModifier {
	return func(disp int) int {
		return disp * button
	}
}

func divModifier(button int) buttonModifier {
	return func(disp int) int {
		return disp / button
	}
}

func octModifier() buttonModifier {
	return func(disp int) int {
		base8Rep := strconv.FormatInt(int64(disp), 8)
		return aoc.Atoi(base8Rep)
	}
}

func bksModifier() buttonModifier {
	return func(disp int) int {
		return disp / 10
	}
}

func repModifier(oldStr, newStr string) buttonModifier {
	return func(disp int) int {
		s := strconv.Itoa(disp)
		out := strings.ReplaceAll(s, oldStr, newStr)
		val, err := strconv.Atoi(out)
		if err != nil {
			return disp
		}
		return val
	}
}

func defModifier(display int) int {
	fmt.Println("something has gone wrong!")
	return 0
}

func isNumber(b byte) bool {
	return (b >= '0' && b <= '9')
}
