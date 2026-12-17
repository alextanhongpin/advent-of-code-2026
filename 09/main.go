package main

import (
	_ "embed"

	"fmt"
	"strings"
)

//go:embed 1.txt
var a string

//go:embed 2.txt
var b string

//go:embed 3.txt
var c string

// Direction bitmasks so each trace tile can represent its two open ports as a single integer.
const (
	u = 1 << iota // Up    (y - 1)
	d             // Down  (y + 1)
	l             // Left  (x - 1)
	r             // Right (x + 1)
)

// Base print time (in microseconds) for each trace tile shape.
var durations = map[rune]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

// Bitmask of open ports for each valid trace tile (every trace connects in 2 directions).
var tiles = map[rune]int{
	'F': d | r,
	'7': l | d,
	'L': u | r,
	'J': u | l,
	'|': u | d,
	'-': l | r,
}

// All candidate trace shapes tested during deduction and backtracking.
var allShapes = []rune{'|', '-', 'F', '7', 'L', 'J'}

// Conn pairs a neighbor offset (dx, dy) with the outgoing port (dir) from the current tile
// and the incoming/return port (opp) expected on the neighbor tile.
type Conn struct {
	dx, dy int
	dir    int
	opp    int
}

var conns = []Conn{
	{-1, 0, l, r},
	{1, 0, r, l},
	{0, -1, u, d},
	{0, 1, d, u},
}

// Board stores the grid in a flat row-major []rune slice for fast indexing and in-place rollback.
type Board struct {
	w, h  int
	cells []rune
}

func main() {
	assert(part1(b), 1853455)
	assert(part1(c), 8072985006)

	assert(part2(a), 662985)
	assert(part2(b), 2663193)
	assert(part2(c), 8701547557)
}

func assert[T comparable](a, b T) {
	if a != b {
		panic(fmt.Errorf("%v != %v", a, b))
	}
	fmt.Println(a)
}

// parseBoard converts a multi-line puzzle string into a fixed-width Board.
// Out-of-bounds or missing cells are treated as obstructions ('#').
func parseBoard(s string) Board {
	s = strings.TrimSpace(s)
	lines := strings.Split(s, "\n")
	h := len(lines)
	w := 0
	for _, line := range lines {
		line = strings.TrimRight(line, "\r")
		if len(line) > w {
			w = len(line)
		}
	}
	cells := make([]rune, w*h)
	for i := range cells {
		cells[i] = '#'
	}
	for y, line := range lines {
		line = strings.TrimRight(line, "\r")
		for x, ch := range line {
			cells[y*w+x] = ch
		}
	}
	return Board{w: w, h: h, cells: cells}
}

func (b Board) idx(x, y int) int { return y*b.w + x }

func (b Board) inBounds(x, y int) bool { return x >= 0 && x < b.w && y >= 0 && y < b.h }

// score computes total print time across all trace tiles:
// base_duration * (1 + distance_from_top + 1000 * distance_from_left).
func (b Board) score() int {
	total := 0
	for y := 0; y < b.h; y++ {
		for x := 0; x < b.w; x++ {
			ch := b.cells[b.idx(x, y)]
			if dur, ok := durations[ch]; ok {
				total += dur * (x*1000 + y + 1)
			}
		}
	}
	return total
}

// allowedShapesAt returns all trace shapes valid for a damaged tile ('.') at (x, y).
// If a neighbor is already a trace tile with an open port pointing to (x, y),
// that port is added to requiredPorts; if a neighbor cannot connect back (or is '#' / out of bounds),
// that direction is added to forbiddenPorts.
func (b Board) allowedShapesAt(x, y int) []rune {
	var requiredPorts int
	var forbiddenPorts int

	for _, cn := range conns {
		nx, ny := x+cn.dx, y+cn.dy
		if !b.inBounds(nx, ny) {
			forbiddenPorts |= cn.dir
			continue
		}
		nch := b.cells[b.idx(nx, ny)]
		if nch == '#' {
			forbiddenPorts |= cn.dir
			continue
		}
		if nch == '.' {
			// Unresolved neighbor can potentially connect or not; keep direction open for now.
			continue
		}
		nmask := tiles[nch]
		if nmask&cn.opp == cn.opp {
			// Neighbor opens toward (x, y), so (x, y) must open back along cn.dir.
			requiredPorts |= cn.dir
		} else {
			// Neighbor does not open toward (x, y), so (x, y) cannot open along cn.dir.
			forbiddenPorts |= cn.dir
		}
	}

	// Conflicting constraints mean no trace shape can satisfy (x, y).
	if requiredPorts&forbiddenPorts != 0 {
		return nil
	}

	var opts []rune
	for _, sh := range allShapes {
		mask := tiles[sh]
		if (mask & requiredPorts) != requiredPorts {
			continue
		}
		if (mask & forbiddenPorts) != 0 {
			continue
		}
		opts = append(opts, sh)
	}
	return opts
}

// propagate repeatedly resolves any '.' tile that has only 1 valid candidate shape,
// logging every modified cell index so backtracking can roll back changes cleanly.
// Returns false if any '.' tile reaches 0 valid shapes (a contradiction).
func propagate(b Board, changedLog *[]int) bool {
	for {
		changed := false
		for y := 0; y < b.h; y++ {
			for x := 0; x < b.w; x++ {
				i := b.idx(x, y)
				if b.cells[i] != '.' {
					continue
				}
				opts := b.allowedShapesAt(x, y)
				if len(opts) == 0 {
					return false
				}
				if len(opts) == 1 {
					b.cells[i] = opts[0]
					*changedLog = append(*changedLog, i)
					changed = true
				}
			}
		}
		if !changed {
			return true
		}
	}
}

// isSingleClosedLoop verifies the final completed board:
// 1. No '#' missing, no '.' remaining.
// 2. Every trace tile has exact degree 2 and bidirectional port agreement with both neighbors.
// 3. Walking along the loop from one trace tile visits every trace tile and returns to start.
func (b Board) isSingleClosedLoop() bool {
	var traces []int
	for i, ch := range b.cells {
		if ch == '#' {
			continue
		}
		if ch == '.' {
			return false
		}
		mask, ok := tiles[ch]
		if !ok {
			return false
		}
		x, y := i%b.w, i/b.w
		deg := 0
		for _, cn := range conns {
			if mask&cn.dir == cn.dir {
				deg++
				nx, ny := x+cn.dx, y+cn.dy
				if !b.inBounds(nx, ny) {
					return false
				}
				ni := b.idx(nx, ny)
				nmask, isTrace := tiles[b.cells[ni]]
				if !isTrace || nmask&cn.opp != cn.opp {
					return false
				}
			}
		}
		if deg != 2 {
			return false
		}
		traces = append(traces, i)
	}

	if len(traces) == 0 {
		return false
	}

	visited := make([]bool, len(b.cells))
	start := traces[0]
	visited[start] = true
	prev := -1
	curr := start
	steps := 1

	for {
		x, y := curr%b.w, curr/b.w
		mask := tiles[b.cells[curr]]
		nextIdx := -1
		for _, cn := range conns {
			if mask&cn.dir == cn.dir {
				nx, ny := x+cn.dx, y+cn.dy
				cand := b.idx(nx, ny)
				if cand != prev {
					nextIdx = cand
					break
				}
			}
		}
		if nextIdx == -1 {
			return false
		}
		if nextIdx == start {
			// Valid only when the loop closes after visiting every single trace tile.
			return steps == len(traces)
		}
		if visited[nextIdx] {
			return false
		}
		visited[nextIdx] = true
		steps++
		prev = curr
		curr = nextIdx
	}
}

// hasEarlySubCycle detects broken ports or premature closed loops while trace tiles
// are still left unconnected elsewhere on the board.
func (b Board) hasEarlySubCycle() bool {
	var totalTraces int
	for _, ch := range b.cells {
		if _, ok := tiles[ch]; ok {
			totalTraces++
		}
	}
	if totalTraces == 0 {
		return false
	}

	seenGlobal := make([]bool, len(b.cells))
	for start := 0; start < len(b.cells); start++ {
		if seenGlobal[start] {
			continue
		}
		if _, ok := tiles[b.cells[start]]; !ok {
			continue
		}

		visited := map[int]int{start: 0}
		prev := -1
		curr := start
		length := 1

		for {
			seenGlobal[curr] = true
			x, y := curr%b.w, curr/b.w
			mask := tiles[b.cells[curr]]
			advanced := false
			for _, cn := range conns {
				if mask&cn.dir != cn.dir {
					continue
				}
				nx, ny := x+cn.dx, y+cn.dy
				if !b.inBounds(nx, ny) {
					return true
				}
				ni := b.idx(nx, ny)
				nch := b.cells[ni]
				if nch == '#' {
					return true
				}
				if nch == '.' {
					// Open end still waiting to connect to a damaged tile.
					continue
				}
				nmask, isTrace := tiles[nch]
				if !isTrace || nmask&cn.opp != cn.opp {
					return true
				}
				if ni == prev {
					continue
				}
				if ni == start {
					// If we return to start early before visiting all traces, this branch cannot form one loop.
					if length != totalTraces {
						return true
					}
					advanced = false
					break
				}
				if _, already := visited[ni]; already {
					// Hit a smaller self-contained sub-cycle.
					return true
				}
				visited[ni] = length
				length++
				prev = curr
				curr = ni
				advanced = true
				break
			}
			if !advanced {
				break
			}
		}
	}
	return false
}

// hasDisconnectedUnblockedRegion checks whether all non-'#' tiles (existing traces and
// remaining '.' tiles) belong to a single 4-connected region. Because '#' tiles block
// traces, two non-'#' regions separated by '#' walls can never join into one single loop.
func (b Board) hasDisconnectedUnblockedRegion() bool {
	totalPassable := 0
	startIdx := -1
	for i, ch := range b.cells {
		if ch != '#' {
			totalPassable++
			if startIdx == -1 {
				startIdx = i
			}
		}
	}
	if totalPassable == 0 {
		return true
	}

	visited := make([]bool, len(b.cells))
	queue := []int{startIdx}
	visited[startIdx] = true
	reached := 1

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		x, y := curr%b.w, curr/b.w
		for _, cn := range conns {
			nx, ny := x+cn.dx, y+cn.dy
			if !b.inBounds(nx, ny) {
				continue
			}
			ni := b.idx(nx, ny)
			if visited[ni] || b.cells[ni] == '#' {
				continue
			}
			visited[ni] = true
			reached++
			queue = append(queue, ni)
		}
	}

	return reached != totalPassable
}

// backtrack searches over remaining '.' cells using:
// 1. Constraint propagation (propagate)
// 2. Early sub-cycle & disconnected-region pruning
// 3. MRV (Minimum Remaining Values) + frontier tie-breaking (preferring cells near existing traces)
func backtrack(b Board, changedLog *[]int) bool {
	logStart := len(*changedLog)
	if !propagate(b, changedLog) {
		rollback(b, changedLog, logStart)
		return false
	}
	if b.hasEarlySubCycle() || b.hasDisconnectedUnblockedRegion() {
		rollback(b, changedLog, logStart)
		return false
	}

	bestIdx := -1
	var bestOpts []rune
	bestScore := 1 << 30

	for y := 0; y < b.h; y++ {
		for x := 0; x < b.w; x++ {
			i := b.idx(x, y)
			if b.cells[i] != '.' {
				continue
			}
			opts := b.allowedShapesAt(x, y)
			if len(opts) == 0 {
				rollback(b, changedLog, logStart)
				return false
			}

			// Count neighboring trace tiles to guide search along active trace frontiers.
			adjTraces := 0
			for _, cn := range conns {
				nx, ny := x+cn.dx, y+cn.dy
				if b.inBounds(nx, ny) {
					if _, isTrace := tiles[b.cells[b.idx(nx, ny)]]; isTrace {
						adjTraces++
					}
				}
			}

			heuristic := len(opts)*10 - adjTraces
			if heuristic < bestScore {
				bestScore = heuristic
				bestIdx = i
				bestOpts = opts
				if len(bestOpts) == 1 {
					break
				}
			}
		}
		if len(bestOpts) == 1 {
			break
		}
	}

	// No '.' cells remain: verify that the completed board is one single closed loop.
	if bestIdx == -1 {
		ok := b.isSingleClosedLoop()
		if !ok {
			rollback(b, changedLog, logStart)
		}
		return ok
	}

	for _, sh := range bestOpts {
		b.cells[bestIdx] = sh
		*changedLog = append(*changedLog, bestIdx)
		if backtrack(b, changedLog) {
			return true
		}
		*changedLog = (*changedLog)[:len(*changedLog)-1]
		b.cells[bestIdx] = '.'
	}

	rollback(b, changedLog, logStart)
	return false
}

// rollback restores all '.' tiles assigned since logStart when a branch fails.
func rollback(b Board, changedLog *[]int, logStart int) {
	for len(*changedLog) > logStart {
		idx := (*changedLog)[len(*changedLog)-1]
		*changedLog = (*changedLog)[:len(*changedLog)-1]
		b.cells[idx] = '.'
	}
}

func part1(input string) int {
	b := parseBoard(input)
	var log []int
	propagate(b, &log)
	return b.score()
}

func part2(input string) int {
	b := parseBoard(input)
	var log []int
	if !backtrack(b, &log) {
		panic("no single closed loop found")
	}
	return b.score()
}
