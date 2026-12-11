package main

import (
	_ "embed"
	"fmt"
	"slices"

	"strings"
)

//go:embed data/09.txt
var d string

func main() {
	run(part1, a, 50104)
	run(part1, b, 251435)
	run(part1, c, 1853455)
	run(part1, d, 0)
	run(part2, "")
}

func part1(s string) int {
	grid := makeGrid(s)
	for {
		var changed bool
		for p, t := range grid {
			if t != '.' {
				continue
			}

			l, lok := grid[addPoint(p, point{x: -1})]
			r, rok := grid[addPoint(p, point{x: 1})]
			u, uok := grid[addPoint(p, point{y: -1})]
			d, dok := grid[addPoint(p, point{y: 1})]
			if !lok && !uok {
				grid[p] = 'F'
				changed = true
				continue
			}
			if !uok && !rok {
				grid[p] = '7'
				changed = true
				continue
			}
			if !dok && !lok {
				grid[p] = 'L'
				changed = true
				continue
			}
			if !dok && !rok {
				grid[p] = 'J'
				changed = true
				continue
			}

			left := []rune{'F', 'L', '-'}
			right := []rune{'7', 'J', '-'}
			up := []rune{'F', '7', '|'}
			down := []rune{'L', 'J', '|'}
			if slices.Contains(left, l) && slices.Contains(right, r) {
				grid[p] = '-'
				changed = true
				continue
			}
			if slices.Contains(up, u) && slices.Contains(down, d) {
				grid[p] = '|'
				changed = true
				continue
			}
			if slices.Contains(down, d) && slices.Contains(right, r) {
				grid[p] = 'F'
				changed = true
				continue
			}
			if slices.Contains(down, d) && slices.Contains(left, l) {
				grid[p] = '7'
				changed = true
				continue
			}
			if slices.Contains(up, t) && slices.Contains(right, r) {
				grid[p] = 'L'
				changed = true
				continue
			}
			if slices.Contains(up, t) && slices.Contains(left, l) {
				grid[p] = 'J'
				changed = true
				continue
			}
			if (l == '|' && d == '-') || (l == '|' && !dok) || (!lok && d == '-') {
				grid[p] = 'L'
				changed = true
				continue
			}
			if (l == '|' && u == '-') || (l == '|' && !uok) || (!lok && u == '-') {
				grid[p] = 'F'
				changed = true
				continue
			}
			if (r == '|' && d == '-') || (r == '|' && !dok) || (!rok && d == '-') {
				grid[p] = 'J'
				changed = true
				continue
			}
			if (r == '|' && u == '-') || (r == '|' && !uok) || (!rok && u == '-') {
				grid[p] = '7'
				changed = true
				continue
			}
			// F7
			// LJ
			switch {
			case l == 'F' && r == '7':
				grid[p] = '-'
				changed = true
			case l == 'F' && r == 'J':
				grid[p] = '-'
				changed = true
			case l == '-' && r == '-':
				grid[p] = '-'
				changed = true
			case l == 'F' && r == '-':
				grid[p] = '-'
				changed = true
			}
		}
		if !changed {
			break
		}
	}

	display(grid)
	return score(grid)
}

func display(grid map[point]rune) {
	var maxX, maxY int
	for p := range grid {
		maxX = max(maxX, p.x)
		maxY = max(maxY, p.y)
	}
	for y := range maxY + 1 {
		for x := range maxX + 1 {
			p := point{x, y}
			if t, ok := grid[p]; !ok {
				fmt.Print("#")
			} else {
				fmt.Print(string(t))
			}
		}
		fmt.Println()
	}
}

func part2(s string) int {
	return 0
}

var durations = map[rune]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

var movements = map[rune]point{
	'u': point{0, -1},
	'd': point{0, 1},
	'l': point{-1, 0},
	'r': point{1, 0},
}

var directions = map[rune]string{
	'|': "ud",
	'-': "lr",
	'F': "ld",
	'7': "rd",
	'L': "ru",
	'J': "lu",
}

func scoreTile(tile rune, p point) int {
	return durations[tile] * (1 + 1000*p.x + p.y)
}

func score(grid map[point]rune) int {
	var total int
	for p, v := range grid {
		total += scoreTile(v, p)
	}
	return total
}

func makeGrid(s string) map[point]rune {
	grid := make(map[point]rune)
	rows := strings.Split(s, "\n")
	for y, row := range rows {
		for x, r := range row {
			if r == '#' {
				continue
			}
			grid[point{x, y}] = r
		}
	}
	return grid
}

var a = `...
.#.
...`

var b = `...#..
......
F...F.
L..7..
......
...#..`

var c = `..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`
