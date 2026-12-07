package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed data/07_a.txt
var b string

func main() {
	//run(part1, a, "10185,13797")
	//run(part1, b, "17845,13930")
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
		parts := strings.Fields(head)
		switch len(parts) {
		case 4:
			points[parts[0]] = parsePoint(parts[len(parts)-1])
		case 5: // B is +17,-161 from A
			a := parts[0]
			d := parsePoint(parts[2])
			b := parts[len(parts)-1]
			aval, aok := points[a]
			bval, bok := points[b]
			if aok && bok {
				continue
			}
			if aok {
				points[b] = minusPoint(aval, d)
				continue
			}
			if bok {
				points[a] = addPoint(bval, d)
				continue
			}
			rows = append(rows, head)
		case 6: // D is between E and B
			a := parts[0]
			b := parts[3]
			c := parts[5]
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
		default:
			panic("unhandled case")
		}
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
