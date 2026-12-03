package main

import "testing"

// Paste the puzzle's example input here.
const example = `obbvb`

func TestPart1(t *testing.T) {
	if got, want := part1(example), 16; got != want {
		t.Errorf("part1(example) = %d, want %d", got, want)
	}
}

const example2 = `rybryb`

func TestPart2(t *testing.T) {
	if got, want := part2(example2), 32; got != want {
		t.Errorf("part2(example) = %d, want %d", got, want)
	}
}
