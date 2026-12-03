package main

import (
	_ "embed"

	"cmp"
	"maps"
	"slices"
	"strings"
)

//go:embed data/01_a.txt
var a string

//go:embed data/01_b.txt
var b string

func main() {
	run(part1, a, 186276)
	run(part1, b, 36376469)
	run(part2, a, 193050)
	run(part2, b, 284762202)
}

func counter(input string) map[string]int {
	input = strings.TrimSpace(input)
	rows := strings.Split(input, "\n")
	m := make(map[string]int)
	for _, row := range rows {
		m[row]++
	}
	return m
}

func solve(asc bool) func(string) int {

	return func(input string) int {
		m := counter(input)
		sortedKeys := slices.SortedFunc(maps.Keys(m), func(i, j string) int {
			var mul = 1
			if !asc {
				mul = -1

			}
			return mul * cmp.Compare(m[i], m[j])
		})
		var result = 1
		for _, k := range sortedKeys[:3] {
			result *= toInt(k)
		}
		return result
	}
}

func part1(input string) int {
	return solve(false)(input)
}

func part2(input string) int {
	return solve(true)(input)
}
