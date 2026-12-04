package main

import "testing"

// Paste the puzzle's example input here.
const example = `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

func TestPart1(t *testing.T) {
	if got, want := part1(example), 16; got != want {
		t.Errorf("part1(example) = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(example), 0; got != want {
		t.Errorf("part2(example) = %d, want %d", got, want)
	}
}
