package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed data/07_a.txt
var b string

func main() {
	run(part1, a, "10185,13797")
	run(part1, b, "17845,13930")
	run(part2, b)
}

func part2(s string) string {
	return solve(s, "X")
}

func part1(s string) string {
	return solve(s, "SHOVEL")
}

func solve(input, target string) string {
	input = strings.TrimSpace(input)
	rows := strings.Split(input, "\n")

	points := make(map[string]point)
	for len(rows) > 0 {
		if _, ok := points[target]; ok {
			break
		}
		var head string
		head, rows = rows[0], rows[1:]
		a, pos, ok := strings.Cut(head, " is at ")
		if ok {
			if _, ok := points[a]; ok {
				continue
			}
			points[a] = parsePoint(pos)
			continue
		}
		if strings.Contains(head, "+") || strings.Contains(head, "-") {
			parts := strings.Fields(head)
			to := parts[0]
			dpos := parsePoint(parts[2])
			from := parts[4]
			_, fok := points[from]
			_, tok := points[to]
			if tok && fok {
				continue
			}
			if pos, ok := points[from]; ok {
				points[to] = addPoint(pos, dpos)
				continue
			}
			if pos, ok := points[to]; ok {
				dpos.x *= -1
				dpos.y *= -1
				points[from] = addPoint(pos, dpos)
				continue
			}
			rows = append(rows, head)
			continue
		}
		if a, target, ok := strings.Cut(head, " is between "); ok {
			b, c, ok := strings.Cut(target, " and ")
			if !ok {
				panic("invalid between")
			}

			aval, aok := points[a]
			bval, bok := points[b]
			cval, cok := points[c]
			if aok && bok && cok {
				continue
			}
			if !aok && bok && cok {
				points[a] = point{(bval.x + cval.x) / 2, (bval.y + cval.y) / 2}
				continue
			}
			if !bok && aok && cok {
				points[b] = point{aval.x*2 - cval.x, aval.y*2 - cval.y}
				continue
			}
			if !cok && aok && bok {
				points[c] = point{aval.x*2 - bval.x, aval.y*2 - bval.y}
				continue
			}
			rows = append(rows, head)
			continue
		}
		panic("unhandled case")
	}
	shovel := points[target]
	return fmt.Sprintf("%d,%d", shovel.x, shovel.y)
}

var a = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`
