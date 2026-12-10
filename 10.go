package main

import (
	_ "embed"

	"strings"
)

//go:embed data/10.txt
var b string

func main() {
	run(part1, a)
	run(part1, b)
	run(part2, "")
}

type state struct {
	p point
	n int
}

func part1(s string) int {
	grids := makeGrids(s)
	bfs := func(start point, grid map[point]rune) int {
		queue := []state{state{p: start}}
		moves := []point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]

			for _, move := range moves {
				p := addPoint(curr.p, move)
				if v, ok := grid[p]; ok {
					delete(grid, p)
					if v == 'S' {
						return curr.n + 1
					}
					queue = append(queue, state{p, curr.n + 1})
				}
			}
		}
		return 0
	}
	var result = 1
	for _, grid := range grids {
		var total int
		for p, t := range grid {
			if t == '@' {
				total += bfs(p, grid)
			}
		}
		result *= total
	}
	return result
}

func part2(s string) int {
	return 0
}

func makeGrids(s string) []map[point]rune {
	parts := strings.Split(s, "\n\n")
	var grids []map[point]rune
	for _, part := range parts {
		rows := strings.Split(part, "\n")
		grid := make(map[point]rune)
		for y, row := range rows {
			for x, r := range row {
				if r == '#' {
					continue
				}
				grid[point{x, y}] = r
			}
		}
		grids = append(grids, grid)
	}
	return grids
}

var a = `###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################

#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################

#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################`
