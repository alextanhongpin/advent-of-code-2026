package main

import (
	_ "embed"
	"fmt"
	"strings"
	"sync"
)

//go:embed data/03_a.txt
var b string

func main() {
	run(part1, `#####
#####
#####
#####
#####`, 30)
	run(part1, b, 427)
	run(part2, `#.###
.##.#
##.##
.#.#.
.##.#`, 5)
	run(part2, `#######
#######
#######
#######
#######
#######
#######`, 196)
	run(part2, b, 2675)
}

func part1(s string) int {
	return solve(s, false)
}

func part2(s string) int {
	return solve(s, true)
}

func solve(s string, rotate bool) int {
	grid := make(map[point]bool)
	rows := strings.Split(s, "\n")
	for y, row := range rows {
		for x, r := range row {
			grid[point{x, y}] = r == '#'
		}
	}
	maxX := len(rows[0])
	maxY := len(rows)
	var result int
	for x := 0; x < maxX; x++ {
		for y := 0; y < maxY; y++ {
			p := point{x, y}
			d := maxX - p.x
			squares := possibleSquares(d, rotate)
			for _, s := range squares {
				tl := addPoint(p, s.tl)
				tr := addPoint(p, s.tr)
				bl := addPoint(p, s.bl)
				br := addPoint(p, s.br)
				if grid[tl] && grid[tr] && grid[bl] && grid[br] {
					result++
				}
			}
		}
	}
	return result
}

type square struct {
	tl point
	tr point
	bl point
	br point
}

var cache sync.Map

func possibleSquares(dim int, rotate bool) []square {
	x0 := 0
	y0 := 0
	key := fmt.Sprintf("square:%d:%t", dim, rotate)
	if v, ok := cache.Load(key); ok {
		return v.([]square)
	}

	var result []square
	for i := 0; i < dim; i++ {
		x1 := x0 + i + 1
		y1 := y0 + i + 1
		tl := point{x0, y0}
		tr := point{x1, y0}
		bl := point{x0, y1}
		br := point{x1, y1}
		result = append(result, square{tl, tr, bl, br})
		if rotate {
			result = append(result, possibleRotations(i)...)
		}
	}
	cache.Store(key, result)
	return result
}

func possibleRotations(dim int) []square {
	key := fmt.Sprintf("rotate:%d", dim)
	if v, ok := cache.Load(key); ok {
		return v.([]square)
	}

	x0 := 0
	y0 := 0
	x1 := dim
	y1 := dim

	var result []square
	for i := 1; i < dim; i++ {
		tl := point{x0 + i, y0}
		tr := point{x1, y0 + i}
		bl := point{x0, y1 - i}
		br := point{x1 - i, y1}
		result = append(result, square{tl, tr, bl, br})
	}
	cache.Store(key, result)
	return result
}
