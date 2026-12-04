// Advent of Code 2026, Day 3: https://adventofcode.com/2026/day/3
package main

import (
	"github.com/jamieyoung5/advent-of-code/internal/aoc"
	"github.com/jamieyoung5/gostrc/strutil"
)

const squareElem = '#'

func main() {
	aoc.Solve(part1, part2)
}

func part1(input string) int {
	return solve(input, false)
}

func part2(input string) int {
	return solve(input, true)
}

func solve(input string, rotation bool) int {
	grid := aoc.Lines(input)

	isTree := func(r, c int) bool {
		return r >= 0 && r < len(grid) &&
			c >= 0 && c < len(grid[r]) &&
			grid[r][c] == squareElem
	}

	type point struct{ r, c int }
	var trees []point
	for r, line := range grid {
		for _, c := range strutil.FindAll(line, squareElem) {
			trees = append(trees, point{r, c})
		}
	}

	var count int
	for i, p := range trees {
		for _, q := range trees[i+1:] {
			dr, dc := q.r-p.r, q.c-p.c

			if !rotation && dr != 0 {
				break
			}

			if dc <= 0 {
				continue
			}

			if isTree(p.r+dc, p.c-dr) && isTree(q.r+dc, q.c-dr) {
				count++
			}
		}
	}

	return count
}
