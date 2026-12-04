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

func part2(s string) int {
	return 0
}

func solve(s string) int {
	for i := 1; i < len(s); i++ {
		h := []rune(strings.Repeat("?", i))
		var valid = true
		for j := 0; j < len(s); j += i {
			sub := []rune(s[j:min(j+i, len(s))])
			for k := range len(sub) {
				if h[k] == '?' {
					h[k] = sub[k]
				}
				if h[k] == '?' || sub[k] == '?' {
					continue
				}
				if h[k] != sub[k] {
					valid = false
					break
				}
			}
			if !valid {
				break
			}
		}
		if valid {
			return len(h)
		}
	}
	return len(s)
}

var a = `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`
