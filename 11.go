package main

import (
	"cmp"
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
	var inputs = []Range{Range{2026, 2026}}
	for i, row := range rows {
		if row == "" {
			continue
		}
		parts := strings.Fields(row)
		parts = parts[2:]
		cond := slices.Contains(parts, "if")
		next := make([]Range, 0, len(inputs))
		lhs := parts[0]
		op := parts[1]
		for _, rng := range inputs {
			// If there is a cond, append as it is.
			if cond {
				op := parts[5]
				val := toInt(parts[6])
				if op == ">" {
					if rng.y <= val {
						next = append(next, rng)
					} else if rng.x > val {
					} else {
						next = append(next, Range{rng.x, min(rng.y, val-1)})
					}
				} else {
					// <
					if rng.x >= val {
						next = append(next, rng)
					} else if rng.y < val {
					} else {
						next = append(next, Range{max(rng.x, val+1), rng.y})
					}
				}
			}
			var a Range
			// rng = acc + 100 if acc < 100
			if lhs == "acc" {
				rhn := toInt(parts[2])
				if op == "+" {
					a = Range{
						x: rng.x - rhn,
						y: rng.y - rhn,
					}
				} else {
					// rng = acc - 100 if acc < 100
					a = Range{
						x: rng.x + rhn,
						y: rng.y + rhn,
					}
				}
			} else {
				// rng = 100 + acc if acc < 100
				lhn := toInt(parts[0])
				if op == "+" {
					a = Range{
						x: rng.x - lhn,
						y: rng.y - lhn,
					}
				} else {
					// rng = 100 - acc if acc < 100
					a = Range{
						x: lhn - rng.x,
						y: lhn - rng.y,
					}
				}
			}
			x, y := a.x, a.y
			a.x = min(x, y)
			a.y = max(x, y)

			if cond {
				op := parts[5]
				val := toInt(parts[6])
				switch op {
				case ">":
					if a.y <= val {
						continue
					}
					if a.x > val {
						next = append(next, a)
						continue
					}
					next = append(next, Range{x: max(val+1, a.x), y: a.y})
				case "<":
					if a.x >= val {
						continue
					}
					if a.y < val {
						next = append(next, a)
						continue
					}
					next = append(next, Range{x: a.x, y: min(a.y, val-1)})
				}
			} else {
				next = append(next, a)
			}
		}
		slices.SortFunc(next, func(a, b Range) int {
			return cmp.Compare(a.x, b.x)
		})

		inputs = nil
		for len(next) > 0 {
			head := next[0]
			next = next[1:]
			if len(inputs) == 0 {
				inputs = append(inputs, head)
				continue
			}
			tail := inputs[len(inputs)-1]
			if AdjacentRange(head, tail) {
				inputs[len(inputs)-1] = Range{
					x: min(tail.x, tail.y, head.x, head.y),
					y: max(tail.x, tail.y, head.x, head.y),
				}
			} else {
				inputs = append(inputs, head)
			}
		}
		fmt.Println(len(inputs), i)
	}
	var count int
	for j, inp := range inputs {
		fmt.Println("RANGE", j, inp.x, inp.y)
		_ = ori
		count += inp.y - inp.x + 1
		//for i := inp.x; i <= inp.y; i++ {
		//if solve(ori, i) == 2026 {
		//count++
		//}
		//}
	}
	return count
}

func part1(s string) int {
	rows := strings.Split(s, "\n")
	acc := 2026
	return solve(rows, acc)
}

func reverse(row string, rng Range) []Range {
	parts := strings.Fields(row)
	parts = parts[2:]
	lhs := parts[0]
	op := parts[1]
	rhs := parts[2]
	cond := parts[3] == "if"
	var result []Range
	if cond {
		op := parts[5]
		val := toInt(parts[6])
		if op == ">" {
			if min(rng.x, rng.y) > val {
				return []Range{rng}
			} else if max(rng.x, rng.y) <= val {

			} else {
				l := Range{rng.x, val}
				r := Range{val + 1, rng.y}
				result = append(result, r)
				rng = l
			}
		} else {
			if min(rng.x, rng.y) > val {
				return []Range{rng}
			} else if max(rng.x, rng.y) <= val {

			} else {
				l := Range{rng.x, val}
				r := Range{val + 1, rng.y}
				result = append(result, r)
				rng = l
			}
		}
	}
	// acc = acc + -8 if acc > 1554

}

func eval(row string, acc int) int {
	parts := strings.Fields(row)
	parts = parts[2:] // Remove "acc ="
	op := parts[1]
	cond := slices.Contains(parts, "if")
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
	lhs := parts[0]
	if lhs == "acc" {
		rhn := toInt(parts[2])
		if op == "+" {
			return acc + rhn
		}

		return acc - rhn
	}
	lhn := toInt(lhs)
	if op == "+" {
		return lhn + acc
	}
	return lhn - acc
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
