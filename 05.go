package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	run(part1, a, 17676)
	run(part2, a, 40180768)
}

var a = `[/3] [*5] [*8] [bksp] [9] [1->9] [2] [oct] [0->3]`

func parse(input string) []func(string) string {
	rows := strings.Fields(input)
	fns := make([]func(string) string, len(rows))
	for i, row := range rows {
		r := row[1 : len(row)-1]
		switch {
		case strings.Contains(r, "->"):
			a, b, _ := strings.Cut(r, "->")
			fns[i] = func(s string) string {
				return strings.ReplaceAll(s, a, b)
			}
		case strings.Contains(r, "/"):
			r = r[1:]
			n := toInt(r)
			fns[i] = func(s string) string {
				return fmt.Sprint(toInt(s) / n)
			}

		case strings.Contains(r, "*"):
			r = r[1:]
			n := toInt(r)
			fns[i] = func(s string) string {
				return fmt.Sprint(toInt(s) * n)
			}
		case r == "bksp":

			fns[i] = func(s string) string {
				return fmt.Sprint(toInt(s) / 10)
			}
		case r == "oct":
			fns[i] = func(s string) string {
				return strconv.FormatInt(int64(toInt(s)), 8)
			}
		default:
			fns[i] = func(s string) string {
				return fmt.Sprint(toInt(s)*10 + toInt(r))
			}
		}
	}
	return fns

}

func part1(s string) int {
	fns := parse(s)
	var result int
	var trav func(i, n int, s string)
	cache := make(map[string]bool)
	trav = func(i, n int, s string) {
		if n == 3 {
			if cache[s] {
				return
			}
			cache[s] = true
			result += toInt(s)
			return
		}
		for j := range len(fns) {
			trav(j, n+1, fns[i](s))
		}
	}
	for i := range len(fns) {
		trav(i, 0, "0")
	}

	return result
}

func part2(s string) int {
	fns := parse(s)
	var result int
	var trav func(i int, s string)
	cache := make(map[string]bool)
	op := make(map[string]bool)
	trav = func(i int, s string) {
		key := fmt.Sprintf("%s:%d", s, i)
		if op[key] {
			return
		}

		op[key] = true

		if len(s) > 4 {
			return
		}
		if !cache[s] {
			result += toInt(s)
		}
		cache[s] = true

		for j := range len(fns) {
			trav(j, fns[i](s))
		}
	}
	for i := range len(fns) {
		trav(i, "0")
	}

	return result
}
