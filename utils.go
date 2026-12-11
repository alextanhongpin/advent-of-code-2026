package main

import (
	"cmp"
	"container/heap"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

func toInt(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func run[T any, V comparable](fn func(T) V, input T, args ...V) {
	output := fn(input)
	fmt.Printf("fn(%s) = %v\n", truncate(fmt.Sprint(input), 32), output)
	if len(args) == 1 {
		want := args[0]
		if want != output {
			panic(fmt.Errorf("want %v, got %v", want, output))
		}
	}
}

func truncate(s string, max int) string {
	// Replace Windows (\r\n) and Unix (\n) newlines with literal "\n"
	replacer := strings.NewReplacer("\r\n", `\n`, "\n", `\n`)
	s = replacer.Replace(s)
	if max <= 3 {
		return "..."[:max]
	}
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max-3]) + "..."
}

type point struct {
	x, y int
}

func parsePoint(s string) point {
	x, y, ok := strings.Cut(s, ",")
	if !ok {
		log.Fatalf("invalid point: %s", s)
	}
	return point{toInt(x), toInt(y)}
}

func manhattanDist(a, b point) int {
	x := a.x - b.x
	y := a.y - b.y
	return x*x + y*y
}

func addPoint(a, b point) point {
	return point{
		x: a.x + b.x,
		y: a.y + b.y,
	}
}

func minusPoint(a, b point) point {
	return point{
		x: a.x - b.x,
		y: a.y - b.y,
	}
}

func difference[T comparable](a, b []T) []T {
	var res []T
	for _, v := range a {
		if slices.Contains(b, v) {
			continue
		}
		res = append(res, v)
	}
	return res
}

func intersect[T comparable](a, b []T) []T {
	var res []T
	for _, v := range b {
		if slices.Contains(a, v) {
			res = append(res, v)
		}
	}
	return res
}

func unique[T cmp.Ordered](s []T) []T {
	slices.Sort(s)
	return slices.Compact(s)
}

func flipHorizontal[T any](s [][]T) {
	slices.Reverse(s)
}

func flipVertical[T any](s [][]T) {
	for _, row := range s {
		slices.Reverse(row)
	}
}

func rotateClockwise[T any](matrix [][]T) {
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

// rotateAnticlockwise rotates an n x n matrix 90 degrees counter-clockwise in-place.
func rotateAnticlockwise[T any](matrix [][]T) {
	n := len(matrix)
	if n == 0 {
		return
	}

	// Step 1: Reverse each row
	for i := 0; i < n; i++ {
		for left, right := 0, n-1; left < right; left, right = left+1, right-1 {
			matrix[i][left], matrix[i][right] = matrix[i][right], matrix[i][left]
		}
	}

	// Step 2: Transpose the matrix (swap elements across the main diagonal)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			matrix[i][j], matrix[j][i] = matrix[j][i], matrix[i][j]
		}
	}
}

// Item represents an element in the priority queue.
type Item[T any] struct {
	value    T
	priority int
	index    int // Needed if you want to update priorities later
}

// PriorityQueue implements heap.Interface and holds Items.
type PriorityQueue[T any] []*Item[T]

func (pq PriorityQueue[T]) Len() int { return len(pq) }

func (pq PriorityQueue[T]) Less(i, j int) bool {
	// Use > for a max-heap (highest priority first)
	// Use < for a min-heap (lowest priority first)
	return pq[i].priority < pq[j].priority
}

func (pq PriorityQueue[T]) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueue[T]) Push(x any) {
	n := len(*pq)
	item := x.(*Item[T])
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue[T]) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // Avoid memory leak
	item.index = -1 // For safety
	*pq = old[0 : n-1]
	return item
}

// update modifies the priority and value of an Item in the queue.
func (pq *PriorityQueue[T]) update(item *Item[T], value T, priority int) {
	item.value = value
	item.priority = priority
	heap.Fix(pq, item.index)
}

type Range struct {
	x, y int
}

func InRange(a Range, v int) bool {
	return v >= a.x && v <= a.y
}

func OverlapRange(a, b Range) bool {
	return max(a.x, b.x) <= min(a.y, b.y)
}

func AdjacentRange(a, b Range) bool {
	if !OverlapRange(a, b) {
		if a.x < b.x {
			return a.y+1 == b.x
		}
		return b.y+1 == a.x
	}
	return false
}
