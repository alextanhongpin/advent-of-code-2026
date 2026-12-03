package main

import (
	_ "embed"
	"strings"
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
	grid := make(map[point]bool)
	rows := strings.Split(s, "\n")
	for y, row := range rows {
		for x, r := range row {
			if r != '#' {
				continue
			}
			grid[point{x, y}] = true
		}
	}
	maxX := len(rows[0])
	var result int
	for p := range grid {
		x := p.x
		y := p.y
		for d := 0; d < maxX-x; d++ {
			x1 := x + d + 1
			y1 := y + d + 1
			if grid[point{x1, y}] && grid[point{x1, y1}] && grid[point{x, y1}] {
				result++
			}
		}
	}
	return result
}

func part2(s string) int {
	grid := make(map[point]bool)
	rows := strings.Split(s, "\n")
	maxX := len(rows[0])
	maxY := len(rows)
	for y, row := range rows {
		for x, r := range row {
			if r != '#' {
				continue
			}
			grid[point{x, y}] = true
		}
	}
	var result int
	for x := 0; x < maxX; x++ {
		for y := 0; y < maxY; y++ {
			p := point{x, y}
			for d := 0; d < maxX-x; d++ {
				tl := p
				tr := addPoint(p, point{x: d + 1})
				bl := addPoint(p, point{y: d + 1})
				br := addPoint(p, point{x: d + 1, y: d + 1})
				// Found a square.
				if grid[tl] && grid[tr] && grid[bl] && grid[br] {
					result++
				}

				// Rotate d times.
				for dx := range d {
					dx++
					tl := addPoint(tl, point{x: dx})
					tr := addPoint(tr, point{y: dx})
					bl := addPoint(bl, point{y: -dx})
					br := addPoint(br, point{x: -dx})
					if grid[tl] && grid[tr] && grid[bl] && grid[br] {
						result++
					}
				}
			}
		}
	}
	return result
}
