package main

import "testing"

// Paste the puzzle's example input here.
const example = `4--9--2
|  |  |
1--6--5
|  |  |
3--8--7`

func TestPart1(t *testing.T) {
	if got, want := part1(example), 6; got != want {
		t.Errorf("part1(example) = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(example), 0; got != want {
		t.Errorf("part2(example) = %d, want %d", got, want)
	}
}
