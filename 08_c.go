package main

import "fmt"

// Part 1: build the string until it covers the password.
func solve(seed string, start, length int) string {
	s := []byte(seed)
	for n := 1; len(s) < start+length-1; n++ {
		chunk := s[n-1 : 2*n-1]
		for i := len(chunk) - 1; i >= 0; i-- {
			s = append(s, chunk[i])
		}
	}
	return string(s[start-1 : start-1+length])
}

// Huge positions: trace a 1-based position back into the seed.
func charAt(seed string, pos int) byte {
	base := len(seed)
	for pos > base {
		n := 1 // find step N whose appended block contains pos
		for base+n*(n+1)/2 < pos {
			n++
		}
		prev := base + (n-1)*n/2 // length before step N
		k := pos - prev          // k-th letter appended on step N
		pos = 2*n - k
	}
	return seed[pos-1]
}

func solveBig(seed string, start, length int) string {
	out := make([]byte, length)
	for i := range out {
		out[i] = charAt(seed, start+i)
	}
	return string(out)
}

func main() {
	fmt.Println(solve("abcde", 60, 8))                          // dceacbed
	fmt.Println(solveBig("hrcqnwdf", 100000000000000+1454, 16)) // dceacbed
}
