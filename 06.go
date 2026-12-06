package main

import (
	_ "embed"

	"cmp"
	"maps"
	"math"
	"slices"
	"sort"
	"strings"
)

//go:embed data/06_a.txt
var b string

func main() {
	run(part1, a, "6")
	run(part1, b, "1631")
	run(part2, a)
}

func parse(input string) map[string][]string {
	m := make(map[string][]string)
	for _, row := range strings.Split(input, "\n") {
		if row == "" {
			break
		}
		a, b, ok := strings.Cut(row, "-")
		if !ok {
			panic("invalid row: " + row)
		}
		c := strings.Split(b, ",")
		m[a] = unique(append(m[a], c...))
		for _, d := range c {
			m[d] = unique(append(m[d], a))
		}
	}
	return m
}

func unique(s []string) []string {
	sort.Strings(s)
	return slices.Compact(s)
}

func part1(s string) string {
	m := parse(s)
	d := int(math.Sqrt(float64(len(m))))
	type item struct {
		depth int
		value string
	}

	var queue []item
	for k, v := range m {
		if len(v) == 2 {
			queue = append(queue, item{
				depth: 0,
				value: k,
			})
		}
	}
	seen := make(map[string]bool)
	result := make(map[string]int)
	for len(queue) > 0 {
		q := queue[0]
		queue = queue[1:]
		if q.depth == d-1 {
			if len(m[q.value]) == 4 {
				result[q.value]++
			}
		}
		if seen[q.value] {
			continue
		}
		seen[q.value] = true
		for _, v := range m[q.value] {
			queue = append(queue, item{
				depth: q.depth + 1,
				value: v,
			})
		}
	}

	keys := slices.Collect(maps.Keys(result))
	slices.SortFunc(keys, func(a, b string) int {
		return -cmp.Compare(result[a], result[b])
	})
	return keys[0]
}

func part2(s string) int {
	m := parse(s)
	g := make(map[point]string)
	d := int(math.Sqrt(float64(len(m))))
	panic("not done")

	return 0
}

func difference(a, b []string) []string {
	var res []string
	for _, v := range a {
		if slices.Contains(b, v) {
			continue
		}
		res = append(res, v)
	}
	return res
}

func intersect(a, b []string) []string {
	var res []string
	for _, v := range b {
		if slices.Contains(a, v) {
			res = append(res, v)
		}
	}
	return res
}

var a = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`
