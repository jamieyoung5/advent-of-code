package main

import "testing"

const example = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func TestPart1(t *testing.T) {
	if got, want := part1(example), 186276; got != want {
		t.Errorf("part1(example) = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(example), 0; got != want {
		t.Errorf("part2(example) = %d, want %d", got, want)
	}
}
