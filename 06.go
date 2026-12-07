package main

import (
	_ "embed"
	"fmt"
	"math/rand"

	"math"
	"slices"
	"sort"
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

func unique(s []string) []string {
	sort.Strings(s)
	return slices.Compact(s)
}

func flipHorizontal(s [][]string) {
	slices.Reverse(s)
}

func flipVertical(s [][]string) {
	for _, row := range s {
		slices.Reverse(row)
	}
}

func rotateClockwise(matrix [][]string) {
	n := len(matrix)

	// 1. Transpose the matrix (swap matrix[i][j] with matrix[j][i])
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			matrix[i][j], matrix[j][i] = matrix[j][i], matrix[i][j]
		}
	}

	// 2. Reverse each row
	for i := 0; i < n; i++ {
		for left, right := 0, n-1; left < right; left, right = left+1, right-1 {
			matrix[i][left], matrix[i][right] = matrix[i][right], matrix[i][left]
		}
	}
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
		// corner
		if len(neighbours) == 2 {
			// Randomly assign position.
			r := neighbours[0]
			d := neighbours[1]
			grid[0][0] = node
			grid[0][1] = r
			grid[1][0] = d
			break
		}
	}
	// Solve top row.
	for i := 2; i < n; i++ {
		if grid[0][i] == "" {
			for node, neighbors := range conns {
				if slices.Contains(grid[0], node) {
					continue
				}
				if len(neighbors) <= 3 {
					ins := intersect(neighbors, []string{grid[0][i-1]})
					if len(ins) == 1 {
						grid[0][i] = node
						break
					}
				}
			}
		}
	}
	// solve left row
	for i := 2; i < n; i++ {
		if grid[i][0] == "" {
			for node, neighbors := range conns {
				valid := true
				for y := range n {
					if grid[y][0] == node {
						valid = false
					}
				}
				if !valid {
					continue
				}
				if len(neighbors) <= 3 {
					ins := intersect(neighbors, []string{grid[i-1][0]})
					if len(ins) == 1 {
						grid[i][0] = node
						break
					}
				}
			}
		}
	}

	for y := 1; y < n; y++ {
		for x := 1; x < n; x++ {
			surroundings := []string{grid[y][x-1], grid[y-1][x]}
			for node, neigbours := range conns {
				var valid = true
				for _, row := range grid {
					if slices.Contains(row, node) {
						valid = false
						break
					}
				}
				if !valid {
					continue
				}
				if len(intersect(surroundings, neigbours)) == 2 {
					grid[y][x] = node
					break
				}
			}
		}
	}

	return grid
}

func difference(a, b []string) []string {
	var res []string
	for _, v := range a {
		if slices.Contains(b, v) {
			continue
		}
		res = append(res, v)
	}
	return res
}

func intersect(a, b []string) []string {
	var res []string
	for _, v := range b {
		if slices.Contains(a, v) {
			res = append(res, v)
		}
	}
	return res
}

var a = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`
