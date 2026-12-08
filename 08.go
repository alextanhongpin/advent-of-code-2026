package main

import (
	"slices"
	"strings"
)

func main() {
	run(part1, a)
	run(part1, b)
	run(part2, a)
}

func part1(s string) string {
	i := 0
	j := 1
	seedStr, start, length := parse(s)
	seed := []rune(seedStr)

	for len(seed) < start+length {
		c := slices.Clone(seed[i : i+j])
		slices.Reverse(c)
		seed = append(seed, c...)
		i++
		j++
	}
	return string(seed[start-1 : start-1+length])
}

func part2(s string) string {
	i := 0
	j := 1
	seedStr, start, length := parse(s)
	seed := []rune(seedStr)
	start += 100000000000000

	for len(seed) < start+length {
		c := slices.Clone(seed[i : i+j])
		slices.Reverse(c)
		seed = append(seed, c...)
		i++
		j++
	}
	return string(seed[start-1 : start-1+length])
}

func parse(s string) (seed string, start, length int) {
	parts := strings.Split(s, "\n")
	seed = strings.TrimPrefix(parts[0], "Seed: ")
	start = toInt(strings.TrimPrefix(parts[1], "Password start: "))
	length = toInt(strings.TrimPrefix(parts[2], "Password length: "))
	return
}

var a = `Seed: abcde
Password start: 60
Password length: 8`

var b = `Seed: hrcqnwdf
Password start: 1454
Password length: 16`
