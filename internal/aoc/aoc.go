// Package aoc holds helper/util stuff
package aoc

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func Input() string { return readInput(2) }

// readInput reads input.txt from the directory of the source file `skip`
// frames up the stack (0 is readInput itself, so 2 is the caller of Input or
// Solve).
func readInput(skip int) string {
	_, file, _, ok := runtime.Caller(skip)
	if !ok {
		panic("aoc: cannot determine caller location")
	}
	path := filepath.Join(filepath.Dir(file), "input.txt")
	b, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Sprintf("aoc: reading input: %v (run `make input` or save it to %s)", err, path))
	}
	return strings.TrimRight(string(b), "\r\n")
}

func Lines(s string) []string {
	s = strings.TrimRight(s, "\r\n")
	if s == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}


func Atoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}
	return n
}
