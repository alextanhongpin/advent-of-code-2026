// You can edit this code!
// Click here and start typing.
package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	// input = `[9] [*9] [/2] [1->9] [oct] [bksp]`
	fmt.Println(solve(input))
}

var input = `[/3] [*5] [*8] [bksp] [9] [1->9] [2] [oct] [0->3]`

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
				if s == "" {
					return ""
				}
				return s[:len(s)-1]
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

func toInt(s string) int {
	if s == "" {
		return 0
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func solve(input string) int {
	fns := parse(input)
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
