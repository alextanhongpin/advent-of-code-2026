package main

import (
	_ "embed"

	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed data/01_a.txt
var a string

//go:embed data/01_b.txt
var b string

func main() {
	fmt.Println(solve(a, false))
	fmt.Println(solve(b, false))
	fmt.Println(solve(a, true))
	fmt.Println(solve(b, true))
}

func solve(input string, asc bool) int {
	input = strings.TrimSpace(input)
	rows := strings.Split(input, "\n")
	m := make(map[int]int)
	for _, row := range rows {
		n := toInt(row)
		m[n] += 1
	}

	var items []item
	for k, v := range m {
		items = append(items, item{
			n:     k,
			count: v,
		})
	}
	slices.SortFunc(items, func(i, j item) int {
		c := cmp.Compare(i.count, j.count)
		if !asc {
			c *= -1
		}
		return c
	})
	var count int = 1
	for i := range 3 {
		count *= items[i].n
	}
	return count
}

type item struct {
	n     int
	count int
}

func toInt(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}
