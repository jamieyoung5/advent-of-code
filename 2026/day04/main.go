// Advent of Code 2026, Day 4: https://adventofcode.com/2026/day/4
package main

import (
	"slices"
	"strings"

	"github.com/jamieyoung5/advent-of-code/internal/aoc"
)

func main() {
	aoc.Solve(part1, part2)
}

func part1(input string) int {
	lines := aoc.Lines(input)

	var count int
	for _, barcode := range lines {
		count += minInstructions(barcode)

	}

	return count
}

func part2(input string) int {
	barcode := strings.Join(aoc.Lines(input), "")
	return minInstructions(barcode)
}

func minInstructions(barcode string) int {
	instructionSet := make([]byte, 0, len(barcode))

	for len(instructionSet) != len(barcode) {
		instructionSet = append(instructionSet, barcode[len(instructionSet)])

		if checkInstructions(instructionSet, barcode[len(instructionSet):]) {
			break
		}
	}

	return len(instructionSet)
}

func checkInstructions(set []byte, barcode string) bool {
	instructions := slices.Clone(set)
	for i, colour := range barcode {
		k := len(instructions)

		if colour == '?' {
			continue
		}

		if instructions[i%k] == '?' {
			instructions[i%k] = byte(colour)
		}

		if instructions[i%k] != byte(colour) {
			return false
		}
	}

	return true
}
