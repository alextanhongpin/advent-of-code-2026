package main

import (
	_ "embed"

	"fmt"
	"math"
	"slices"
	"strings"
)

//go:embed 1.txt
var a string

//go:embed 2.txt
var b string

func main() {
	fmt.Println(solve(a))
	fmt.Println(solve(b))
}

func solve(s string) int {
	recursives, mundanes := parseInput(s)
	cache := make(map[string]map[Door]int)
	moves := expand(cache, recursives, mundanes, "T", 9)
	return moves[Door{"w", "e"}] - 1
}

func bfs(grid Grid, start, end Point) int {
	type state struct {
		point Point
		steps int
	}

	moves := []Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	seen := make(map[Point]bool)
	var q = []state{{start, 1}}
	for len(q) > 0 {
		h := q[0]
		q = q[1:]
		if seen[h.point] {
			continue
		}
		seen[h.point] = true
		t, ok := grid[h.point]
		// Out of bound or obstacle.
		if !ok || t == "#" {
			continue
		}
		if h.point == end {
			return h.steps
		}
		for _, m := range moves {
			q = append(q, state{
				point: addPoint(h.point, m),
				steps: h.steps + 1,
			})
		}
	}
	return -1
}

type Door struct {
	Enter, Exit string
}

func possibleMoves(grid Grid) map[Door]int {
	d := int(math.Sqrt(float64(len(grid))))
	res := make(map[Door]int)
	doors := []Point{{d / 2, 0}, {d / 2, d - 1}, {0, d / 2}, {d - 1, d / 2}}
	labels := []string{"n", "s", "w", "e"}
	for i, enter := range labels {
		for j, exit := range labels {
			if j <= i {
				continue
			}
			steps := bfs(grid, doors[i], doors[j])
			if steps == -1 {
				continue
			}
			res[Door{Enter: enter, Exit: exit}] = steps
			res[Door{Enter: exit, Exit: enter}] = steps
		}
	}
	return res
}

func expand(cache map[string]map[Door]int, recursives, mundanes map[string]Grid, room string, depth int) map[Door]int {
	key := fmt.Sprintf("%s:%d", room, depth)
	if res, ok := cache[key]; ok {
		return res
	}
	if depth == 0 {
		moves := possibleMoves(mundanes[room])
		cache[key] = moves
		return moves
	}

	grid := recursives[room]
	d := int(math.Sqrt(float64(len(grid))))
	doors := []Point{{d / 2, 0}, {d / 2, d - 1}, {0, d / 2}, {d - 1, d / 2}}
	labels := []string{"n", "s", "w", "e"}
	opposites := []string{"s", "n", "e", "w"}
	moves := []Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
	type state struct {
		start, end  Point
		enter, exit string
		steps       int
	}

	res := make(map[Door]int)
	var q []state
	for i, door := range doors {
		q = append(q, state{
			start: door,
			end:   door,
			enter: labels[i],
			exit:  opposites[i],
			steps: 0,
		})
	}
	seen := make(map[string]bool)
	for len(q) > 0 {
		h := q[0]
		q = q[1:]
		k := fmt.Sprintf("%v:%v:%s:%s", h.start, h.end, h.enter, h.exit)
		if seen[k] {
			//continue
		}
		seen[k] = true

		t := grid[h.end]
		curr := h.end
		if _, ok := grid[curr]; !ok {
			curr.x = min(max(0, curr.x), d-1)
			curr.y = min(max(0, curr.y), d-1)
			i := slices.Index(doors, curr)
			if i == -1 {
				continue
			}
			h.exit = labels[i]
			h.end = curr
			if h.enter == h.exit {
				continue
			}
			key := Door{Enter: h.enter, Exit: h.exit}
			steps, ok := res[key]
			if ok {
				res[key] = min(steps, h.steps)
			} else {
				res[key] = h.steps
			}
			continue
		}
		enter := opposites[slices.Index(labels, h.exit)]
		for door, steps := range expand(cache, recursives, mundanes, t, depth-1) {
			if door.Enter != enter {
				continue
			}
			delta := moves[slices.Index(labels, door.Exit)]
			q = append(q, state{
				start: h.start,
				end:   addPoint(curr, delta),
				enter: h.enter,
				exit:  door.Exit,
				steps: h.steps + steps,
			})
		}
	}
	cache[key] = res
	return res
}

type Grid map[Point]string

func parseGrid(s string) Grid {
	grid := make(Grid)
	rows := strings.Split(s, "\n")
	for y, row := range rows {
		for x, r := range row {
			grid[Point{x, y}] = string(r)
		}
	}
	return grid
}

func parseInput(s string) (recursives, mundanes map[string]Grid) {
	mundanes = make(map[string]Grid)
	recursives = make(map[string]Grid)
	rows := strings.SplitSeq(s, "\n\n\n")
	for row := range rows {
		parts := strings.Split(row, "\n\n")
		label := parts[0][6:7]
		recursive := parseGrid(parts[1])
		mundane := parseGrid(parts[2])
		mundanes[label] = mundane
		recursives[label] = recursive
	}
	return
}

type Point struct {
	x, y int
}

func addPoint(a, b Point) Point {
	return Point{
		x: a.x + b.x,
		y: a.y + b.y,
	}
}
