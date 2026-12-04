package main

import (
	_ "embed"
	"strings"
)

//go:embed data/04_a.txt
var b string

func main() {
	run(part1, a, 16)
	run(part1, b, 7971)
	run(part1, strings.Join(strings.Split(a, "\n"), ""), 29)
	run(part1, strings.Join(strings.Split(b, "\n"), ""), 1655)
}

func part1(s string) int {
	rows := strings.Split(s, "\n")
	var res int
	for _, row := range rows {
		res += solve(row)
	}
	return res
}

func solve(input string) int {
	s := []rune(input)
	l := 1
	var r []rune
	for {
		valid := true
		r = []rune(strings.Repeat("?", l))
		for i, c := range s {
			// Use modulo to track cyclical positions.
			j := i % l
			if r[j] == '?' {
				r[j] = c
			}
			if r[j] == '?' || c == '?' {
				continue
			}
			if r[j] != c {
				l++
				valid = false
				break
			}
		}
		if valid {
			break
		}
	}
	return min(l, len(s))
}

var a = `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`
