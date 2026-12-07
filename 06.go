package main

import (
	_ "embed"
	"fmt"
	"math/rand"

	"math"
	"slices"
	"strings"
)

//go:embed data/06_a.txt
var b string

func main() {
	run(part1, a, "6")
	run(part1, b, "1631")
	run(part2, b, "33,50")
}

func parse(input string) map[string][]string {
	m := make(map[string][]string)
	for _, row := range strings.Split(input, "\n") {
		if row == "" {
			break
		}
		a, b, ok := strings.Cut(row, "-")
		if !ok {
			panic("invalid row: " + row)
		}
		c := strings.Split(b, ",")
		m[a] = unique(append(m[a], c...))
		for _, d := range c {
			m[d] = unique(append(m[d], a))
		}
	}
	return m
}

func part2(s string) string {
	grid := makeGrid(s)
	one := point{47, 30}
	two := point{29, 59}
	three := point{56, 35}
	for {
		switch rand.Intn(3) {
		case 0:
			flipHorizontal(grid)
		case 1:
			flipVertical(grid)
		case 2:
			rotateClockwise(grid)
		}
		var c1, c2, c3, c4 point
		for y, row := range grid {
			if x := slices.Index(row, "1"); x != -1 {
				c1 = point{x, y}
			}
			if x := slices.Index(row, "2"); x != -1 {
				c2 = point{x, y}
			}
			if x := slices.Index(row, "3"); x != -1 {
				c3 = point{x, y}
			}
			if x := slices.Index(row, "2026"); x != -1 {
				c4 = point{x, y}
			}
		}
		if minusPoint(three, one) == minusPoint(c3, c1) && minusPoint(two, one) == minusPoint(c2, c1) {
			target := addPoint(c4, minusPoint(one, c1))
			return fmt.Sprintf("%d,%d", target.x, target.y)
		}
	}
	return ""
}

func part1(s string) string {
	grid := makeGrid(s)
	n := len(grid) / 2
	return grid[n][n]
}

func makeGrid(s string) [][]string {
	conns := parse(s)
	n := int(math.Sqrt(float64(len(conns))))
	grid := make([][]string, n)
	for i := range n {
		grid[i] = make([]string, n)
	}

	for node, neighbours := range conns {
		// Found a corner.
		if len(neighbours) == 2 {
			grid[0][0] = node
			delete(conns, node)
			break
		}
	}

	// Solve perimeter.
	for grid[0][1] == "" {
		for i := 1; i < n; i++ {
			for node, neighbours := range conns {
				// Edges and corners have neighbours <= 3.
				if len(intersect([]string{grid[0][i-1]}, neighbours)) == 1 && len(neighbours) <= 3 {
					grid[0][i] = node
					delete(conns, node)
					break
				}
			}
		}
		rotateAnticlockwise(grid)
	}

	// Fill the centers (have len(neighbours) == 4).
	for y := 1; y < n; y++ {
		for x := 1; x < n; x++ {
			surroundings := []string{grid[y][x-1], grid[y-1][x]}
			for node, neighbours := range conns {
				// Must have at least two intersections.
				if len(intersect(surroundings, neighbours)) == 2 {
					grid[y][x] = node
					delete(conns, node)
					break
				}
			}
		}
	}

	return grid
}

var a = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`
