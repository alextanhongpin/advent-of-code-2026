package main

import (
	_ "embed"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

//go:embed 1.txt
var a string

//go:embed 2.txt
var b string

func main() {
	fmt.Println(part1(a))
	fmt.Println(part1(b))
	fmt.Println(part2(b))
}

func part1(input string) Point {
	return solve(input, "SHOVEL")
}

func part2(input string) Point {
	return solve(input, "X")
}

func solve(input, target string) Point {
	rows := strings.Split(input, "\n")

	// Keep track of variables.
	vars := make(map[string]int)
	lhs := make([][]float64, 0)
	rhs := make([]Point, 0)

	addVar := func(s string) int {
		i, ok := vars[s]
		if ok {
			return i
		}
		vars[s] = len(vars)
		return vars[s]
	}

	for _, row := range rows {
		parts := strings.Fields(row)
		vals := make([]float64, len(vars))

		grow := func(n int) {
			for range n - len(vals) {
				vals = append(vals, 0)
			}
		}
		switch len(parts) {
		case 4: // is at
			a := parts[0]
			val := parts[3]
			i := addVar(a)
			grow(i + 1)
			vals[i] = 1.0
			lhs = append(lhs, vals)
			rhs = append(rhs, parsePoint(val))
		case 5: // from
			a := parts[0]
			val := parts[2]
			b := parts[4]

			i := addVar(a)
			j := addVar(b)
			grow(max(i+1, j+1))
			vals[i] = 1.0
			vals[j] = -1.0
			lhs = append(lhs, vals)
			rhs = append(rhs, parsePoint(val))
		case 6: // between
			a := parts[0]
			b := parts[3]
			c := parts[5]

			i := addVar(a)
			j := addVar(b)
			k := addVar(c)
			grow(max(i+1, j+1, k+1))
			vals[i] = 2.0
			vals[j] = -1.0
			vals[k] = -1.0
			lhs = append(lhs, vals)
			rhs = append(rhs, Point{})
		}
	}

	for i, l := range lhs {
		for range len(vars) - len(l) {
			l = append(l, 0)
		}
		lhs[i] = l
	}
	//fmt.Println(len(lhs), len(lhs[0]), len(rhs), len(vars))
	//fmt.Println(vars)
	res, _, err := SolvePointSystem(lhs, rhs)
	if err != nil {
		panic(err)
	}
	return res[vars[target]]
}

func parsePoint(s string) Point {
	a, b, ok := strings.Cut(s, ",")
	if !ok {
		panic("invalid Point: " + s)
	}
	return Point{
		X: float64(toInt(a)),
		Y: float64(toInt(b)),
	}
}

func toInt(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

type Point struct {
	X, Y float64
}

const epsilon = 1e-9

// SolvePointSystem solves A * P = B where P is a slice of n unknown Points,
// A is an m x n coefficient matrix, and B is a slice of m target Points.
func SolvePointSystem(A [][]float64, B []Point) ([]Point, bool, error) {
	m := len(A)
	if m == 0 || len(B) != m {
		return nil, false, errors.New("row count mismatch between A and B")
	}
	n := len(A[0])

	// Build augmented matrix of size m x (n + 2): [A | B.X | B.Y]
	mat := make([][]float64, m)
	for i := range m {
		if len(A[i]) != n {
			return nil, false, errors.New("jagged matrix A")
		}
		mat[i] = make([]float64, n+2)
		copy(mat[i], A[i])
		mat[i][n] = B[i].X
		mat[i][n+1] = B[i].Y
	}

	pivotRow := 0
	pivotCols := make([]int, 0, m)

	// Gauss-Jordan Elimination to RREF across all n+2 columns
	for col := 0; col < n && pivotRow < m; col++ {
		maxRow := pivotRow
		for r := pivotRow + 1; r < m; r++ {
			if math.Abs(mat[r][col]) > math.Abs(mat[maxRow][col]) {
				maxRow = r
			}
		}

		if math.Abs(mat[maxRow][col]) < epsilon {
			continue
		}

		mat[pivotRow], mat[maxRow] = mat[maxRow], mat[pivotRow]

		pivotVal := mat[pivotRow][col]
		for c := col; c < n+2; c++ {
			mat[pivotRow][c] /= pivotVal
		}

		for r := range m {
			if r != pivotRow && math.Abs(mat[r][col]) > epsilon {
				factor := mat[r][col]
				for c := col; c < n+2; c++ {
					mat[r][c] -= factor * mat[pivotRow][c]
				}
			}
		}

		pivotCols = append(pivotCols, col)
		pivotRow++
	}

	// Check for inconsistency in either X (col n) or Y (col n+1)
	for r := pivotRow; r < m; r++ {
		if math.Abs(mat[r][n]) > epsilon || math.Abs(mat[r][n+1]) > epsilon {
			return nil, false, errors.New("system is inconsistent (no solution)")
		}
	}

	// Extract particular Point solutions (free variables default to {0, 0})
	points := make([]Point, n)
	for r, col := range pivotCols {
		points[col] = Point{
			X: mat[r][n],
			Y: mat[r][n+1],
		}
	}

	isUnique := len(pivotCols) == n
	return points, isUnique, nil
}
