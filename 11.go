package main

import (
	_ "embed"
	"strings"
)

//go:embed data/11.txt
var b string

func main() {
	run(part1, a)
	run(part1, b)
	run(part2, "")
}

func part2(s string) int {
	return 0
}

func part1(s string) int {
	rows := strings.Split(s, "\n")
	acc := 2026
	for _, row := range rows {
		row = strings.TrimPrefix(row, "acc = ")
		a, b, ok := strings.Cut(row, " if ")
		if ok {
			if less, ok := strings.CutPrefix(b, "acc < "); ok {
				if acc >= toInt(strings.TrimSpace(less)) {
					continue
				}
			}
			if more, ok := strings.CutPrefix(b, "acc > "); ok {
				if acc <= toInt(strings.TrimSpace(more)) {
					continue
				}
			}
		}
		if rest, ok := strings.CutPrefix(a, "acc - "); ok {
			acc -= toInt(rest)
		}
		if rest, ok := strings.CutPrefix(a, "acc + "); ok {
			acc += toInt(rest)
		}
		if rest, ok := strings.CutSuffix(a, " + acc"); ok {
			acc += toInt(rest)
		}
		if rest, ok := strings.CutSuffix(a, " - acc"); ok {
			acc = toInt(rest) - acc
		}
	}
	return acc
}

var a = `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`
