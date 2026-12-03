package main

import (
	"fmt"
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
