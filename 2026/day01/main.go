// Advent of Code 2026, Day 1: https://adventofcode.com/2026/day/1
package main

import (
	"container/heap"
	"fmt"

	"github.com/jamieyoung5/advent-of-code/internal/aoc"
)

func main() {
	input := aoc.Input()
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func part1(input string) int {
	return solve(input, mostCommon)
}

func part2(input string) int {
	return solve(input, leastCommon)
}

func solve(input string, less func(a, b Element) bool) int {

	counts := make(map[int]int)
	for _, row := range aoc.Lines(input) {
		counts[aoc.Atoi(row)]++
	}

	h := &Heap[Element]{items: make([]Element, 0, 3+1), less: less}
	for num, count := range counts {
		heap.Push(h, Element{num: num, count: count})
		if h.Len() > 3 {
			heap.Pop(h)
		}
	}

	product := 1
	for _, e := range h.items {
		product *= e.num
	}
	return product
}

func mostCommon(a, b Element) bool  {
	return a.count < b.count
}

func leastCommon(a, b Element) bool {
	return a.count > b.count
}

type Element struct {
	num   int
	count int
}

type Heap[T any] struct {
	items []T
	less  func(a, b T) bool
}

func (h *Heap[T]) Len() int {
	return len(h.items)
}

func (h *Heap[T]) Less(i, j int) bool {
	return h.less(h.items[i], h.items[j])
}

func (h *Heap[T]) Swap(i, j int) {
	h.items[i], h.items[j] = h.items[j], h.items[i]
}

func (h *Heap[T]) Push(x any) {
	h.items = append(h.items, x.(T))
}

func (h *Heap[T]) Pop() any {
	old := h.items
	n := len(old)
	x := old[n-1]
	h.items = old[:n-1]
	return x
}
