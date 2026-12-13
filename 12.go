package main

import (
	_ "embed"

	"fmt"
	"math"
	"strings"
)

//go:embed data/12.txt
var b string

func main() {
	run(part1, a)
	clear(cache)
	run(part1, b)
}

func part1(s string) int {
	recursive, mundane := parse(s)
	m := expand(recursive, mundane, 'T', 9)
	return m["l:r"] - 1
}

var cache map[string]map[string]int

func init() {
	cache = make(map[string]map[string]int)
}

func expand(recursive, mundane map[rune]map[point]rune, s rune, depth int) map[string]int {
	key := fmt.Sprintf("%s:%d", string(s), depth)
	if n, ok := cache[key]; ok {
		return n
	}
	if depth == 0 {
		cache[key] = possiblePaths(mundane[s])
		return cache[key]
	}
	opposite := map[string]string{
		"l": "r",
		"r": "l",
		"u": "d",
		"d": "u",
	}
	moves := map[string]point{
		"l": point{-1, 0},
		"r": point{1, 0},
		"u": point{0, -1},
		"d": point{0, 1},
	}
	type state struct {
		start point
		pos   point
		steps int
		dir   string
		all   string
	}
	grid := recursive[s]
	d := int(math.Sqrt(float64(len(grid))))
	up, down, left, right := point{d / 2, 0}, point{d / 2, d - 1}, point{0, d / 2}, point{d - 1, d / 2}
	exits := map[point]rune{
		up:    'u',
		down:  'd',
		left:  'l',
		right: 'r',
	}
	q := []state{
		{start: left, pos: left, dir: "r", steps: 0},
		{start: right, pos: right, dir: "l", steps: 0},
		{start: up, pos: up, dir: "d", steps: 0},
		{start: down, pos: down, dir: "u", steps: 0},
	}

	res := make(map[string]int)
	for len(q) > 0 {
		h := q[0]
		q = q[1:]
		deltas := expand(recursive, mundane, grid[h.pos], depth-1)
		if r, ok := exits[h.pos]; ok && h.pos != h.start {
			key := opposite[h.dir] + ":" + string(r)
			steps := h.steps + deltas[key]
			res[key] = steps

			continue
		}
		for shift, steps := range deltas {
			if string(shift[0]) != opposite[h.dir] {
				continue
			}
			d := string(shift[len(shift)-1])
			q = append(q, state{
				start: h.start,
				pos:   addPoint(h.pos, moves[d]),
				steps: h.steps + steps,
				dir:   d,
				all:   h.all + d,
			})
		}
	}

	cache[key] = res
	return res
}

func parseGrid(s string) map[point]rune {
	grid := make(map[point]rune)
	for y, row := range strings.Split(s, "\n") {
		for x, r := range row {
			grid[point{x, y}] = r
		}
	}
	return grid
}

func possiblePaths(grid map[point]rune) map[string]int {
	d := int(math.Sqrt(float64(len(grid))))
	moves := map[rune]point{
		'l': point{0, d / 2},
		'r': point{d - 1, d / 2},
		'u': point{d / 2, 0},
		'd': point{d / 2, d - 1},
	}

	res := make(map[string]int)
	for start, a := range moves {
		for end, b := range moves {
			if start == end {
				continue
			}
			steps := bfs(grid, a, b)
			if steps == -1 {
				continue
			}
			res[fmt.Sprintf("%s:%s", string(start), string(end))] = steps
		}
	}
	return res
}

func bfs(grid map[point]rune, start, end point) int {
	type state struct {
		p point
		n int
	}
	moves := []point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	seen := make(map[point]bool)
	q := []state{{start, 1}}
	for len(q) > 0 {
		h := q[0]
		q = q[1:]
		if seen[h.p] {
			continue
		}
		seen[h.p] = true
		t, ok := grid[h.p]
		if !ok {
			continue
		}
		if t == '#' {
			continue
		}
		if h.p == end {
			return h.n
		}
		for _, m := range moves {
			q = append(q, state{addPoint(h.p, m), h.n + 1})
		}
	}
	return -1
}

func parse(s string) (recursive, mundane map[rune]map[point]rune) {
	recursive = make(map[rune]map[point]rune)
	mundane = make(map[rune]map[point]rune)
	parts := strings.Split(s, "\n\n\n")
	for _, part := range parts {
		rows := strings.Split(part, "\n\n")
		k := rune(rows[0][6])
		recursive[k] = parseGrid(rows[1])
		mundane[k] = parseGrid(rows[2])
	}

	return
}

var a = `Room "T":

92tt9
2929t
TTt2T
ttt29
99t9t

##.##
##..#
..#..
#...#
##.##


Room "t":

t9tt9
9t2tt
t9t9t
tt22t
9tt29

##.##
##..#
..#..
#..##
##.##


Room "9":

92229
ttt9t
t2ttt
t9t29
9tt9t

##.##
###.#
..#..
#.###
##.##


Room "2":

92299
222t2
222t2
9t222
29229

##.##
#..##
..#..
##..#
##.##`
