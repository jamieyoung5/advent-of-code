package aoc

import (
	"flag"
	"fmt"
	"slices"
	"time"
)

func Solve[A, B any](part1 func(string) A, part2 func(string) B) {
	bench := flag.Int("bench", 0, "run each part x times then report min/median/mean")
	flag.Parse()

	input := readInput(2)
	run("Part 1", func() any { return part1(input) }, *bench)
	run("Part 2", func() any { return part2(input) }, *bench)
}

func run(name string, f func() any, n int) {
	start := time.Now()
	ans := f()
	first := time.Since(start)

	if n <= 1 {
		fmt.Printf("%s: %v (%s)\n", name, ans, round(first))
		return
	}

	times := make([]time.Duration, n)
	times[0] = first
	for i := 1; i < n; i++ {
		start := time.Now()
		f()
		times[i] = time.Since(start)
	}

	slices.Sort(times)
	var sum time.Duration
	for _, t := range times {
		sum += t
	}

	fmt.Printf("%s: %v (min %s, median %s, mean %s over %d runs)\n",
		name, ans, round(times[0]), round(times[n/2]), round(sum/time.Duration(n)), n)
}

func round(d time.Duration) time.Duration {
	switch {
	case d >= time.Second:
		return d.Round(time.Millisecond)
	case d >= time.Millisecond:
		return d.Round(10 * time.Microsecond)
	case d >= time.Microsecond:
		return d.Round(10 * time.Nanosecond)
	}
	return d
}
