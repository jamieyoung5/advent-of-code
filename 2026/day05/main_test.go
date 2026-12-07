package main

import "testing"

// Paste the puzzle's example input here.
const example = `[9] [*9] [/2] [1->9] [oct] [bksp]`

func TestPart1(t *testing.T) {
	if got, want := part1(example), 4268; got != want {
		t.Errorf("part1(example) = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(example), 35332647; got != want {
		t.Errorf("part2(example) = %d, want %d", got, want)
	}
}
