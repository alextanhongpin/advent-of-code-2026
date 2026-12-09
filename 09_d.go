// Part 1: deduce every damaged trace ('.') that can only be ONE shape, then
// add up the print time of all traces we know.
//
// Usage: go run part1.go < input.txt
//
// Key facts from the puzzle:
//   - Every tile is either an obstruction '#' or a trace that connects in
//     EXACTLY two directions (no T-junctions, no dead ends).
//   - A '.' is a trace whose shape we don't know yet.
//   - Two neighbouring tiles are "connected" only if BOTH point at each other.
//
// Strategy (a simple "fill in the forced ones, repeat" loop):
//  1. For a '.', look at its four sides and sort them into
//     MUST    - a known neighbouring trace points at us, so we must point back
//     CANT    - edge of board, '#', or a known trace that doesn't point at us
//     UNKNOWN - neighbour is another '.', so no information yet
//  2. Of the six shapes, keep those that use every MUST side and avoid every
//     CANT side.
//  3. If exactly one shape is left, it's forced: write it into the grid.
//  4. Filling a tile gives its neighbours new information, so sweep the whole
//     board again, until a full sweep changes nothing.
//
// Tiny walk-through with the top-left of the first example:
//
//	F..#..      (0,0): up = off board (CANT), left = off board (CANT)
//	......             => only down+right remain => 'F'
//
//	F.7#..      (0,2) became '7' the same way (up is off board, right is '#').
//	                   Now (0,1) has 'F' on its left that points right (MUST L)
//	                   and '7' on its right that points left (MUST R) => '-'.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// conn: for each shape, the sides it connects to (U=up, D=down, L=left, R=right).
//
//	'|' joins up and down        '-' joins left and right
//	'F' joins down and right     '7' joins down and left
//	'L' joins up and right       'J' joins up and left
var conn = map[byte]string{'|': "UD", '-': "LR", 'F': "DR", '7': "DL", 'L': "UR", 'J': "UL"}

// cost: base print time (microseconds) of each shape, before the position factor.
var cost = map[byte]int{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}

// step: for each side of a tile, {row change, column change, facing side}.
// "facing side" is the side of the NEIGHBOUR that touches us. For example, the
// tile above us (step {-1,0}) touches us with its Down side ('D'), so for it
// to connect to us it must contain 'D'. Values are ints, so 'D' is stored as
// its byte value and converted back with rune(...) when used.
var step = map[byte][3]int{
	'U': {-1, 0, 'D'}, // tile above: row-1, its Down side faces us
	'D': {1, 0, 'U'},  // tile below: row+1, its Up side faces us
	'L': {0, -1, 'R'}, // tile to the left: col-1, its Right side faces us
	'R': {0, 1, 'L'},  // tile to the right: col+1, its Left side faces us
}

func main() {
	// ---- Read the grid from stdin into a mutable 2D byte slice. -----------
	// We edit it in place: '.' tiles get overwritten as we deduce them.
	var g [][]byte
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		if l := strings.TrimSpace(sc.Text()); l != "" { // skip blank lines
			g = append(g, []byte(l))
		}
	}
	H, W := len(g), len(g[0]) // board height (rows) and width (columns)

	// ---- Deduction loop. ---------------------------------------------------
	// Keep sweeping the board until a whole sweep fills in nothing new.
	for changed := true; changed; {
		changed = false

		for r := 0; r < H; r++ {
			for c := 0; c < W; c++ {
				// Only damaged tiles need deducing; everything else is final.
				if g[r][c] != '.' {
					continue
				}

				// Step 1: classify each of the four sides of this tile.
				must, cant := "", "" // sides we must use / must not use
				for _, side := range "UDLR" {
					s := step[byte(side)]
					nr, nc := r+s[0], c+s[1] // the neighbour on that side

					switch {
					case nr < 0 || nr >= H || nc < 0 || nc >= W || g[nr][nc] == '#':
						// Off the board or an obstruction: nothing can connect.
						cant += string(side)

					case g[nr][nc] == '.':
						// Neighbour is also unknown: it tells us nothing yet.

					case strings.ContainsRune(conn[g[nr][nc]], rune(s[2])):
						// Neighbour is a known trace and its facing side is one
						// it connects to: it reaches toward us, so we must
						// reach back (every trace has exactly two connections,
						// and an unanswered connection would be a dead end).
						must += string(side)

					default:
						// Neighbour is a known trace that does NOT reach toward
						// us. If we connected to it, it couldn't connect back,
						// so we must not use this side.
						cant += string(side)
					}
				}

				// Step 2: find every shape consistent with those constraints.
				var fit []byte
				for shape, sides := range conn {
					ok := true
					for _, m := range must { // must use all MUST sides
						ok = ok && strings.ContainsRune(sides, m)
					}
					for _, x := range cant { // must use no CANT side
						ok = ok && !strings.ContainsRune(sides, x)
					}
					if ok {
						fit = append(fit, shape)
					}
				}

				// Step 3: exactly one candidate means the tile is forced.
				// (Zero would mean a contradiction; several means we can't
				// tell yet, so we leave it as '.' and revisit next sweep.)
				if len(fit) == 1 {
					g[r][c] = fit[0]
					changed = true // new info: neighbours may now be deducible
				}
			}
		}
	}

	// ---- Add up the print time. -------------------------------------------
	// Each known trace costs: base time * position factor, where
	//     position factor = 1 + row + 1000*column
	// (row = tiles between it and the top edge, column = tiles between it
	// and the left edge). Tiles still '.' and obstructions '#' cost nothing;
	// they're skipped because they have no entry in the cost map.
	total := 0
	for r := 0; r < H; r++ {
		for c := 0; c < W; c++ {
			if base, ok := cost[g[r][c]]; ok {
				total += base * (1 + r + 1000*c)
			}
		}
	}
	fmt.Println(total)
}
