package main

import (
	_ "embed"
	"fmt"

	"container/heap"
	"maps"
	"strings"
)

//go:embed data/10.txt
var b string

func main() {
	run(part1, a, 48384)
	run(part1, b, 35880192000)
	run(part2, a, 11424)
	run(part2, b, 866455425)
}

func bfs(start point, grid map[point]rune) int {
	type state struct {
		p point
		n int
	}
	grid = maps.Clone(grid)
	queue := []state{state{start, 0}}
	moves := []point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if v, ok := grid[curr.p]; ok {
			if v == 'S' {
				return curr.n
			}
			delete(grid, curr.p)

			for _, move := range moves {
				p := addPoint(curr.p, move)
				queue = append(queue, state{p, curr.n + 1})
			}
		}
	}
	return -1
}

func part1(s string) int {
	grids := makeGrids(s)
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
	grids := makeGrids(s)
	type state struct {
		robots []point
		dir    string
		steps  int
	}

	moves := []point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	directions := []string{"r", "l", "d", "u"}
	var result int = 1
	for _, grid := range grids {
		var robots []point
		var priority int
		for p, t := range grid {
			if t == '@' {
				priority += bfs(p, grid)
				robots = append(robots, p)
			}
		}
		pq := make(PriorityQueue[state], 0)
		heap.Init(&pq)
		heap.Push(&pq, &Item[state]{
			value: state{
				robots: robots,
			},
			priority: priority,
		})
		cache := make(map[point]int)
		getDist := func(p point) int {
			if d, ok := cache[p]; ok {
				return d
			}
			n := bfs(p, grid)
			cache[p] = n
			return n
		}

		sc := make(map[string]int)
		for pq.Len() > 0 {
			item := heap.Pop(&pq).(*Item[state])
			var goal = true
			for _, p := range item.value.robots {
				goal = goal && grid[p] == 'S'
				if !goal {
					break
				}
			}
			if goal {
				result *= item.value.steps
				break
			}
			key := fmt.Sprintf("%v:%v", item.value.robots, item.value.dir)
			if d, ok := sc[key]; ok && d <= item.value.steps {
				continue
			}
			sc[key] = item.value.steps
			for i, move := range moves {
				var curr int
				next := make([]point, len(item.value.robots))
				var count int
				//var valid bool
				for i, r := range item.value.robots {
					p := addPoint(r, move)
					if _, ok := grid[p]; ok {
						count++
						next[i] = p
					} else {
						next[i] = r
					}
					curr = max(curr, getDist(next[i]))
				}
				if count == 0 {
					continue
				}
				heap.Push(&pq, &Item[state]{
					value: state{
						robots: next,
						steps:  item.value.steps + 1,
						dir:    directions[i],
					},
					priority: curr + item.value.steps,
				})
			}
		}
	}

	return result
}

func makeGrids(s string) []map[point]rune {
	parts := strings.Split(s, "\n\n")
	grids := make([]map[point]rune, len(parts))
	for i, part := range parts {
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
		grids[i] = grid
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
