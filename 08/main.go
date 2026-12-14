package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed 1.txt
var a string

//go:embed 2.txt
var b string

func main() {
	assert(part1(a), "dceacbed")
	assert(part1(b), "hfdwnrcnqcdwnqhf")
	assert(part2(a), "edebcaac")
	assert(part2(b), "rchfddcqnrchfnwd")
}

func part2(s string) string {
	/*
			n=1

			abcde a

			n=2
			abcde a cb

			n=3
			abcde a cb edc
			01234 0 21 432
		P:12345 6 78 9

		To find the offset of e at index 8 (Position 9), it is 2*(n-1), which is 4
	*/
	seed, start, length := parseInput(s)
	start += 100000000000000
	base := len(seed)

	charAt := func(pos int) byte {
		// It is very easy to confuse between the length and the positional index (from 0).
		for pos > base {
			n := 1
			for base+n*(n+1)/2 < pos {
				n++
			}
			prev := base + n*(n-1)/2
			// The +1 converts this to index:
			//   offset := pos - (prev + 1)
			// The + 1 change it back to positional:
			//   pos = 2*(n-1) - offset + 1
			// It can be simplified to the below:
			offset := pos - prev
			pos = 2*n - offset
		}
		// Change positional to index based.
		return seed[pos-1]
	}
	var res []byte
	for i := range length {
		res = append(res, charAt(start+i))
	}
	return string(res)
}
func part1(s string) string {
	seed, start, length := parseInput(s)

	i, j := 0, 1
	for len(seed) < start+length {
		r := []rune(seed[i : i+j])
		slices.Reverse(r)
		seed += string(r)
		i++
		j++
	}
	return seed[start-1 : start-1+length]
}

func parseInput(s string) (seed string, start, length int) {
	parts := strings.Split(s, "\n")
	trimPrefix := func(s string) string {
		_, rest, _ := strings.Cut(s, ": ")
		return rest
	}

	seed = trimPrefix(parts[0])
	start = toInt(trimPrefix(parts[1]))
	length = toInt(trimPrefix(parts[2]))
	return
}

func toInt(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func assert[T comparable](a, b T) {
	if a != b {
		panic(fmt.Errorf("%v != %v", a, b))
	}
	fmt.Println(a)
}
