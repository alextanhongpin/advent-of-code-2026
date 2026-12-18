package main

import (
	_ "embed"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

//go:embed 1.txt
var a string

//go:embed 2.txt
var b string

func main() {
	assert(part1(a), 3545)
	assert(part1(b), 114416610143)
	assert(part2(a), 40)
	assert(part2(b), 192157933204408)
}

func part1(input string) int {
	input = strings.TrimSpace(input)
	rows := strings.Split(input, "\n")
	acc := 2026
	for _, row := range rows {
		parts := strings.Fields(row)
		lhs := parts[2]
		op := toOp(parts[3])
		rhs := parts[4]
		cond := slices.Contains(parts, "if")
		if cond {
			op := parts[7]
			val := toInt(parts[8])
			switch op {
			case "<":
				if acc >= val {
					continue
				}
			case ">":
				if acc <= val {
					continue
				}
			}
		}
		if lhs == "acc" {
			acc = acc + op*toInt(rhs)
		} else {
			acc = toInt(lhs) + op*acc
		}
	}
	return acc
}

func part2(input string) int {
	input = strings.TrimSpace(input)
	rows := strings.Split(input, "\n")
	slices.Reverse(rows)

	var result = []Interval{{2026, 2026}}
	for _, row := range rows {
		parts := strings.Fields(row)
		lhs := parts[2]
		rhs := parts[4]
		cond := slices.Contains(parts, "if")

		tmp := make([]Interval, len(result))
		for i, res := range result {
			// Note that the input only has new = old + <n> if acc
			// or new = <n> - old for if condition.
			if lhs == "acc" {
				tmp[i] = Interval{res.Lo - toInt(rhs), res.Hi - toInt(rhs)}
			} else {
				tmp[i] = Interval{toInt(lhs) - res.Hi, toInt(lhs) - res.Lo}
			}
		}

		if !cond {
			result = merge(tmp...)
			continue
		}
		op := parts[7]
		val := toInt(parts[8])
		run, skip := Interval{val + 1, math.MaxInt}, Interval{math.MinInt, val}
		if op == "<" {
			run, skip = Interval{math.MinInt, val - 1}, Interval{val, math.MaxInt}
		}
		result = merge(append(intersect(run, tmp...), intersect(skip, result...)...)...)
	}
	var count int
	for _, i := range result {
		count += i.Hi - i.Lo + 1
	}

	return count
}

func assert[T comparable](a, b T) {
	if a != b {
		panic(fmt.Errorf("%v != %v", a, b))
	}
	fmt.Println(a)
}

func toOp(op string) int {
	if op == "+" {
		return 1
	}
	return -1
}

func toInt(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

type Interval struct {
	Lo, Hi int
}

func Intersect(a, b Interval) Interval {
	return Interval{
		Lo: max(a.Lo, b.Lo),
		Hi: min(a.Hi, b.Hi),
	}
}

func Overlap(a, b Interval) bool {
	return max(a.Lo, b.Lo) <= min(a.Hi, b.Hi)
}

func Adjacent(a, b Interval) bool {
	return a.Hi+1 == b.Lo
}

func Merge(a, b Interval) Interval {
	return Interval{
		Lo: min(a.Lo, b.Lo),
		Hi: max(a.Hi, b.Hi),
	}
}

func merge(ins ...Interval) []Interval {
	slices.SortFunc(ins, func(a, b Interval) int {
		return a.Lo - b.Lo
	})

	var res []Interval
	for len(ins) > 0 {
		h := ins[0]
		ins = ins[1:]
		if len(res) == 0 {
			res = append(res, h)
			continue
		}
		t := res[len(res)-1]
		if Overlap(h, t) || Adjacent(t, h) {
			res[len(res)-1] = Merge(h, t)
		} else {
			res = append(res, h)
		}
	}
	return res
}

func intersect(in Interval, ins ...Interval) []Interval {
	var res []Interval
	for _, v := range ins {
		if Overlap(v, in) {
			res = append(res, Intersect(v, in))
		}
	}
	return res
}
