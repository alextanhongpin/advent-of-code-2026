// Soft serve mainboard repair.
//
// Usage:
//
//	go run main.go <part> [input-file] [v]
//	  part        1 = deduce what we can, 2 = full single-loop repair
//	  input-file  defaults to stdin if omitted or "-"
//	  v           (part 2 only) also print the repaired board
//
// Approach:
//
//	Every non-obstruction tile is a trace with exactly two connections, so each
//	tile has one of six possible shapes. We track the set of still-possible
//	shapes per tile as a 6-bit mask and prune with constraint propagation.
//	Part 1 stops after propagation; part 2 adds a backtracking search that
//	also rejects any premature closed loop.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Direction bits used to describe which sides a shape connects to.
const (
	U = 1 << iota // up
	D             // down
	L             // left
	R             // right
)

// The six trace shapes, the sides each one connects, and its base print time.
// The three slices are index-aligned: shapes[i] connects sdirs[i], costs cost[i].
var shapes = []byte{'|', '-', 'F', '7', 'L', 'J'}
var sdirs = []int{U | D, L | R, D | R, D | L, U | R, U | L}
var cost = []int{2, 3, 5, 7, 11, 13}

// dir describes one neighbour direction: its bit, the opposite bit (the side
// of the neighbour that faces us), and the row/column offset.
type dir struct{ bit, opp, dr, dc int }

var dirs = []dir{{U, D, -1, 0}, {D, U, 1, 0}, {L, R, 0, -1}, {R, L, 0, 1}}

const all = 63 // mask with all six shapes possible

// Board state shared by the functions below.
var (
	H, W   int    // board height and width
	obst   []bool // obst[u] is true if tile u is a '#'
	nCells int    // number of trace tiles (non-obstructions)
)

// popcnt counts the shapes still possible in a mask.
func popcnt(x uint8) int {
	n := 0
	for ; x != 0; x &= x - 1 {
		n++
	}
	return n
}

// canState reports whether any shape left in mask p can have its connection
// toward side d equal to val (true = connected, false = not connected).
func canState(p uint8, d int, val bool) bool {
	for i := 0; i < 6; i++ {
		if p&(1<<i) != 0 && ((sdirs[i]&d != 0) == val) {
			return true
		}
	}
	return false
}

// inBounds reports whether (r,c) is on the board.
func inBounds(r, c int) bool { return r >= 0 && r < H && c >= 0 && c < W }

// propagate prunes impossible shapes until nothing changes (arc consistency).
// A shape survives at tile u only if, for each of the four sides:
//   - the side is off-board or an obstruction  -> the shape must NOT use it
//   - the side is another trace tile           -> that neighbour must still be
//     able to agree (connect back if we connect, not connect if we don't).
//
// queue holds the tiles to (re)check; whenever a tile changes, its neighbours
// are re-queued. Returns false if some tile runs out of shapes (contradiction).
func propagate(st []uint8, queue []int) bool {
	inq := make([]bool, len(st))
	for _, q := range queue {
		inq[q] = true
	}
	for len(queue) > 0 {
		u := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		inq[u] = false
		if obst[u] {
			continue
		}
		r, c := u/W, u%W
		p := st[u]
		var np uint8 // surviving shapes
		for i := 0; i < 6; i++ {
			if p&(1<<i) == 0 {
				continue
			}
			ok := true
			for _, d := range dirs {
				nr, nc := r+d.dr, c+d.dc
				want := sdirs[i]&d.bit != 0 // does this shape connect that way?
				if !inBounds(nr, nc) || obst[nr*W+nc] {
					if want { // can't connect into a wall or off the board
						ok = false
						break
					}
					continue
				}
				if !canState(st[nr*W+nc], d.opp, want) {
					ok = false
					break
				}
			}
			if ok {
				np |= 1 << i
			}
		}
		if np == 0 {
			return false
		}
		if np != p {
			st[u] = np
			// This tile's options shrank, so its neighbours may shrink too.
			for _, d := range dirs {
				nr, nc := r+d.dr, c+d.dc
				if inBounds(nr, nc) && !obst[nr*W+nc] {
					v := nr*W + nc
					if !inq[v] {
						inq[v] = true
						queue = append(queue, v)
					}
				}
			}
		}
	}
	return true
}

// ---------------------------------------------------------------- Part 1 ---

// part1 sums the print time of every tile whose shape is fully determined,
// weighted by the position factor 1 + row + 1000*column.
func part1(st []uint8) int {
	total := 0
	for u := range st {
		if obst[u] || popcnt(st[u]) != 1 {
			continue // obstructions and still-ambiguous tiles cost nothing
		}
		for i := 0; i < 6; i++ {
			if st[u] == 1<<i {
				total += cost[i] * (1 + u/W + 1000*(u%W))
			}
		}
	}
	return total
}

// ---------------------------------------------------------------- Part 2 ---

// checkCycles looks at the connections already decided and rejects the state
// if they form a closed loop that does not cover every trace tile (a loop
// that is "too small" can never grow into the single big circuit).
// It uses union-find over decided tiles and their connected neighbours.
func checkCycles(st []uint8) bool {
	n := len(st)
	par := make([]int, n)
	sz := make([]int, n) // component sizes, valid at roots
	for i := range par {
		par[i], sz[i] = i, 1
	}
	find := func(x int) int {
		for par[x] != x {
			par[x] = par[par[x]] // path halving
			x = par[x]
		}
		return x
	}
	for u := 0; u < n; u++ {
		if obst[u] || popcnt(st[u]) != 1 {
			continue // only decided tiles contribute certain edges
		}
		si := 0
		for st[u] != 1<<si { // recover the shape index
			si++
		}
		r, c := u/W, u%W
		for _, d := range dirs {
			if sdirs[si]&d.bit == 0 {
				continue
			}
			v := (r+d.dr)*W + (c + d.dc)
			// If the neighbour is also decided it will report this same edge,
			// so only add it once (from the smaller index).
			if popcnt(st[v]) == 1 && v < u {
				continue
			}
			a, b := find(u), find(v)
			if a == b {
				// Edge closes a loop: legal only if it contains every tile.
				if sz[a] != nCells {
					return false
				}
			} else {
				par[a] = b
				sz[b] += sz[a]
			}
		}
	}
	return true
}

// search is a backtracking solver. It picks the undecided tile with the fewest
// options, tries each, propagates, and recurses. States are copied per branch
// so backtracking is just discarding the copy. Returns a fully decided board
// forming one loop, or nil if this branch is impossible.
func search(st []uint8) []uint8 {
	if !checkCycles(st) {
		return nil
	}
	// Choose the most constrained undecided tile (minimum remaining values).
	best, bc := -1, 99
	for u := range st {
		if obst[u] {
			continue
		}
		if k := popcnt(st[u]); k > 1 && k < bc {
			best, bc = u, k
		}
	}
	if best < 0 {
		return st // everything decided and checkCycles passed -> one big loop
	}
	for i := 0; i < 6; i++ {
		if st[best]&(1<<i) == 0 {
			continue
		}
		cp := make([]uint8, len(st))
		copy(cp, st)
		cp[best] = 1 << i // guess this shape
		// Re-check the guessed tile and its neighbours.
		r, c := best/W, best%W
		q := []int{best}
		for _, d := range dirs {
			nr, nc := r+d.dr, c+d.dc
			if inBounds(nr, nc) && !obst[nr*W+nc] {
				q = append(q, nr*W+nc)
			}
		}
		if !propagate(cp, q) {
			continue
		}
		if res := search(cp); res != nil {
			return res
		}
	}
	return nil
}

// ------------------------------------------------------------------ main ---

func main() {
	if len(os.Args) < 2 || (os.Args[1] != "1" && os.Args[1] != "2") {
		fmt.Fprintln(os.Stderr, "usage: main <1|2> [input-file|-] [v]")
		os.Exit(2)
	}
	part := os.Args[1]

	// Read from the given file, or stdin.
	f := os.Stdin
	if len(os.Args) > 2 && os.Args[2] != "-" {
		var err error
		if f, err = os.Open(os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	var grid []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		if l := strings.TrimSpace(sc.Text()); l != "" {
			grid = append(grid, l)
		}
	}
	verbose := len(os.Args) > 3 && os.Args[3] == "v"

	// Build the initial state: '.' may be any shape, a known trace is fixed to
	// its shape, '#' is an obstruction.
	H, W = len(grid), len(grid[0])
	st := make([]uint8, H*W)
	obst = make([]bool, H*W)
	var q []int
	for r := 0; r < H; r++ {
		for c := 0; c < W; c++ {
			u := r*W + c
			switch ch := grid[r][c]; ch {
			case '#':
				obst[u] = true
			case '.':
				st[u] = all
				nCells++
			default:
				for i, s := range shapes {
					if s == ch {
						st[u] = 1 << i
					}
				}
				nCells++
			}
			if !obst[u] {
				q = append(q, u)
			}
		}
	}

	// Deduce everything forced by local constraints.
	if !propagate(st, q) {
		fmt.Println("no solution (contradiction)")
		os.Exit(1)
	}

	if part == "1" {
		fmt.Println(part1(st))
		return
	}

	// Part 2: search for the single closed loop covering all trace tiles.
	res := search(st)
	if res == nil {
		fmt.Println("no solution")
		os.Exit(1)
	}
	total := 0
	for r := 0; r < H; r++ {
		line := make([]byte, W)
		for c := 0; c < W; c++ {
			u := r*W + c
			if obst[u] {
				line[c] = '#'
				continue
			}
			for i := 0; i < 6; i++ {
				if res[u] == 1<<i {
					line[c] = shapes[i]
					total += cost[i] * (1 + r + 1000*c)
				}
			}
		}
		if verbose {
			fmt.Println(string(line))
		}
	}
	fmt.Println(total)
}
