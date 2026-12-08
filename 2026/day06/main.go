// Advent of Code 2026, Day 6: https://adventofcode.com/2026/day/6
package main

import (
	"fmt"
	"strings"

	"github.com/jamieyoung5/advent-of-code/internal/aoc"
)

type point struct{ x, y int }

func (p point) sub(q point) point { return point{p.x - q.x, p.y - q.y} }

func main() {
	aoc.Solve(part1, part2)
}

func part1(input string) int {
	grid := untangle(parse(input))
	mid := len(grid) / 2
	return grid[mid][mid]
}

func part2(input string) int {
	p := locate(parse(input), map[int]point{
		1: {47, 30},
		2: {29, 59},
		3: {56, 35},
	}, 2026)

	fmt.Printf("%d,%d\n", p.x, p.y)
	return 0
}

func parse(input string) map[int][]int {
	adj := make(map[int][]int)
	for _, line := range aoc.Lines(input) {
		id, rest, _ := strings.Cut(line, "-")
		a := aoc.Atoi(id)
		for _, other := range strings.Split(rest, ",") {
			b := aoc.Atoi(other)
			adj[a] = append(adj[a], b)
			adj[b] = append(adj[b], a)
		}
	}
	return adj
}

func untangle(adj map[int][]int) [][]int {
	var corner int
	for id, ns := range adj {
		if len(ns) == 2 {
			corner = id
			break
		}
	}

	seen := map[int]bool{corner: true}
	row := []int{corner}

	cur := adj[corner][0]
	for {
		row = append(row, cur)
		seen[cur] = true
		if len(adj[cur]) == 2 {
			break
		}
		for _, n := range adj[cur] {
			if !seen[n] && len(adj[n]) < 4 {
				cur = n
				break
			}
		}
	}

	grid := [][]int{row}
	for len(grid) < len(row) {
		above := grid[len(grid)-1]
		below := make([]int, len(above))
		for i, id := range above {
			for _, n := range adj[id] {
				if !seen[n] {
					below[i] = n
					seen[n] = true
					break
				}
			}
		}
		grid = append(grid, below)
	}

	return grid
}

func locate(adj map[int][]int, anchors map[int]point, target int) point {
	pos := make(map[int]point)
	for y, row := range untangle(adj) {
		for x, id := range row {
			pos[id] = point{x, y}
		}
	}

	u, v := pos[2].sub(pos[1]), pos[3].sub(pos[1])
	U, V := anchors[2].sub(anchors[1]), anchors[3].sub(anchors[1])

	d := pos[target].sub(pos[1])
	det := u.x*v.y - v.x*u.y
	a := d.x*v.y - v.x*d.y
	b := u.x*d.y - d.x*u.y

	return point{
		anchors[1].x + (a*U.x+b*V.x)/det,
		anchors[1].y + (a*U.y+b*V.y)/det,
	}
}
