package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
)

//go:embed data/11.txt
var b string

func main() {
	run(part1, a, 3545)
	run(part1, b, 114416610143)
	run(part2, a, 40)
	run(part2, b)
}

func part2(s string) int {
	rows := strings.Split(s, "\n")
	ori := slices.Clone(rows)
	slices.Reverse(rows)
	var inputs = []int{2026}
	for i, row := range rows {
		if row == "" {
			continue
		}
		parts := strings.Fields(row)
		parts = parts[2:]
		cond := slices.Contains(parts, "if")
		next := make([]int, 0, len(inputs))
		op := parts[1]
		for _, val := range inputs {
			if eval(row, val) == val && cond {
				next = append(next, val)
			}
			var a int
			if parts[0] == "acc" {
				if op == "+" {
					a = val - toInt(parts[2])
				} else {
					a = val + toInt(parts[2])
				}
			} else {
				if op == "+" {
					a = val - toInt(parts[0])
				} else {
					a = toInt(parts[0]) - val
				}
			}

			c := slices.Clone(rows[:i+1])
			slices.Reverse(c)
			if solve(c, a) == 2026 {
				if eval(row, a) == val {
					next = append(next, a)
				}
			}
		}
		inputs = next
		slices.Sort(inputs)
		inputs = slices.Compact(inputs)
		fmt.Println(len(inputs), i)
	}
	var count int
	for _, inp := range inputs {
		if solve(ori, inp) == 2026 {
			count++
		}
	}
	return count
}

func part1(s string) int {
	rows := strings.Split(s, "\n")
	acc := 2026
	return solve(rows, acc)
}

func eval(row string, acc int) int {
	parts := strings.Fields(row)
	parts = parts[2:]
	op := parts[1]
	cond := len(parts) > 3
	if cond {
		lt := parts[5] == "<"
		n := toInt(parts[6])
		if lt && acc >= n {
			return acc
		}
		if !lt && acc <= n {
			return acc
		}
	}
	a := parts[0]
	b := parts[2]
	var m, n int
	if a == "acc" {
		m = acc
		n = toInt(b)
	} else {
		m = toInt(a)
		n = acc
	}
	if op == "+" {
		acc = m + n
	} else {
		acc = m - n
	}
	return acc
}

func solve(rows []string, acc int) int {
	for _, row := range rows {
		if row == "" {
			continue
		}
		acc = eval(row, acc)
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
