// Advent of Code 2026, Day 11, Part Two.
//
// Goal: count the starting values (location IDs) for which the program ends
// with 2026. The starting values are unbounded, so we can't try them all.
//
// Instead we run the program backwards. We keep the set of accumulator values
// that, from the current line onwards, end at 2026. We begin after the last
// line with just {2026}. Once we've stepped back past the first line, the set
// holds every valid starting value.
//
// The set is stored as intervals, so the cost depends on how fragmented the
// set gets, not on how large the numbers are.
package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

// inf stands in for infinity. It's far beyond any value we expect, but small
// enough that adding or subtracting program constants won't overflow.
const inf = 1 << 60

// Interval is an inclusive range [Lo, Hi].
type Interval struct{ Lo, Hi int }

// intersect returns the parts of s that lie inside c. We use it to apply an
// instruction's condition to a set of values.
func intersect(s []Interval, c Interval) []Interval {
	var out []Interval
	for _, v := range s {
		lo, hi := max(v.Lo, c.Lo), min(v.Hi, c.Hi)
		if lo <= hi {
			out = append(out, Interval{lo, hi})
		}
	}
	return out
}

// merge sorts s and joins intervals that overlap or touch. This keeps the set
// small and ensures no value is counted twice.
func merge(s []Interval) []Interval {
	slices.SortFunc(s, func(a, b Interval) int { return a.Lo - b.Lo })
	var out []Interval
	for _, v := range s {
		if n := len(out); n > 0 && v.Lo <= out[n-1].Hi+1 {
			out[n-1].Hi = max(out[n-1].Hi, v.Hi)
			continue
		}
		out = append(out, v)
	}
	return out
}

// atoi parses an integer and stops the program on bad input.
func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal(err)
	}
	return n
}

// solve returns how many starting values make the program end at target.
func solve(input string, target int) int {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	s := []Interval{{target, target}} // values wanted AFTER the current line

	for i := len(lines) - 1; i >= 0; i-- {
		// acc = acc + X [if acc < Y]
		// acc = X - acc [if acc < Y]
		// Split on spaces: f[2] is "acc" for an add, otherwise it's X.
		// With a condition, f[7] is the operator and f[8] is Y.
		f := strings.Fields(lines[i])

		// pre: the values that land in s IF the instruction runs, found by
		// undoing the instruction.
		pre := make([]Interval, len(s))
		for j, v := range s {
			if f[2] == "acc" {
				// new = old + X, so old = new - X (shift the interval).
				x := atoi(f[4])
				pre[j] = Interval{v.Lo - x, v.Hi - x}
			} else {
				// new = X - old, so old = X - new. This mirrors the
				// interval, so Hi and Lo swap places.
				x := atoi(f[2])
				pre[j] = Interval{x - v.Hi, x - v.Lo}
			}
		}

		if len(f) == 5 { // unconditional
			s = merge(pre)
			continue
		}

		// run: values where the condition is true.
		// skip: values where it's false (the exact complement of run).
		y := atoi(f[8])
		run, skip := Interval{-inf, y - 1}, Interval{y, inf}
		if f[7] == ">" {
			run, skip = Interval{y + 1, inf}, Interval{-inf, y}
		}
		// A value before this line is valid if either:
		//   - the instruction runs on it and the result is in s, or
		//   - the instruction is skipped and the value is already in s.
		// The condition tests the OLD value, which is why we filter after
		// undoing the instruction.
		s = merge(append(intersect(pre, run), intersect(s, skip)...))
	}

	// Intervals don't overlap and include both ends, so add up their sizes.
	total := 0
	for _, v := range s {
		total += v.Hi - v.Lo + 1
	}
	return total
}

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	b, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(solve(string(b), 2026))
}
