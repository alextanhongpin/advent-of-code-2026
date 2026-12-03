package main

import (
	_ "embed"
	"strings"
)

//go:embed data/03_a.txt
var b string

func main() {
	run(part1, a)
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
#######`)
	run(part2, b, 2675)
}

func part1(s string) int {
	grid := make(map[point]bool)
	maxX := 0
	maxY := 0
	for y, row := range strings.Split(s, "\n") {
		for x, r := range row {
			if r != '#' {
				continue
			}
			grid[point{x, y}] = true
			maxX = max(maxX, x)
			maxY = max(maxY, y)
		}
	}
	maxX++
	maxY++
	var result int
	for p := range grid {
		x := p.x
		y := p.y
		for d := 1; d < maxX; d++ {
			x1 := x + d
			y1 := y + d
			if grid[point{x1, y}] && grid[point{x1, y1}] && grid[point{x, y1}] {
				result++
			}
		}
	}
	return result
}

func part2(s string) int {
	grid := make(map[point]bool)
	maxX := 0
	maxY := 0
	for y, row := range strings.Split(s, "\n") {
		for x, r := range row {
			if r != '#' {
				continue
			}
			grid[point{x, y}] = true
			maxX = max(maxX, x)
			maxY = max(maxY, y)
		}
	}
	maxX++
	maxY++
	var result int
	for x := 0; x < maxX; x++ {
		for y := 0; y < maxY; y++ {
			for d := 0; d < maxX; d++ {
				x1 := x + d + 1
				y1 := y + d + 1
				if grid[point{x, y}] && grid[point{x1, y}] && grid[point{x1, y1}] && grid[point{x, y1}] {
					result++
				}

				// Rotate:
				for dx := range d {
					dx++
					tl := point{x + dx, y}
					tr := point{x1, y + dx}
					bl := point{x, y1 - dx}
					br := point{x1 - dx, y1}
					if tl.x >= maxX {
						break
					}
					if grid[tl] && grid[tr] && grid[bl] && grid[br] {
						result++
					}
				}
			}
		}
	}
	return result
}

var a = `#######
#######
#######
#######
#######
#######
#######`
