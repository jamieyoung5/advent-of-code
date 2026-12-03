// Advent of Code 2026, Day 2: https://adventofcode.com/2026/day/2
package main

import (
	"cmp"
	"slices"

	"github.com/jamieyoung5/advent-of-code/internal/aoc"
)

var waypoints = map[rune]int {
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	aoc.Solve(part1, part2)
}

func part1(input string) int {
	input = aoc.Lines(input)[0]

	return calc(input)
}

func part2(input string) int {
	input = aoc.Lines(input)[0]

	inputRunes := []rune(input)
	slices.SortFunc(inputRunes, func(a rune, b rune) int {
		valA, valB := waypoints[a], waypoints[b]
		if valA == 0 {
			valA = 6
		}
		if valB == 0 {
			valB = 6
		}

		return cmp.Compare(valB, valA)
	})

	return calc(string(inputRunes))
}

func calc(input string) int {

	var distance int
	var last int
	for _, wp := range input {


		if waypoints[wp] > last {
			distance += waypoints[wp] - last
		} else {
			distance += waypoints[wp]
			distance += 6-last
		}
		last = waypoints[wp]
	}

	return distance
}
