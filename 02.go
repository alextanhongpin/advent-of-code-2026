package main

import (
	"strings"
)

var waypoint = "roygbv"

func main() {
	run(part1, "roygbv", 11)
	run(part1, "vbgyor", 30)
	run(part1, "vvvvvv", 35)
	run(part1, input, 3769)
	run(part2, "vrvbvg", 33)
	run(part2, "groovyyoyo", 55)
	run(part2, input, 6175)
}

func walk(at int, s string) (dist int, pos int) {
	i := strings.Index(waypoint, s)

	n := len(waypoint)
	switch {
	case i < at:
		return n - at + i, i
	case i > at:
		return i - at, i
	default:
		return n, i
	}
}

func part2(prog string) int {
	c := make(map[string]int)
	for i := range len(prog) {
		s := string(prog[i])
		c[s]++
	}
	var i int

	var result int
	for len(c) != 0 {
		var bestColor string
		var bestDist, nextIndex int
		for s := range c {
			d, j := walk(i, s)
			if d > bestDist {
				bestColor = s
				bestDist = d
				nextIndex = j
			}
		}
		// At the same index, it makes a full circle.
		result += bestDist + (c[bestColor]-1)*len(waypoint)
		delete(c, bestColor)
		i = nextIndex
	}
	return result
}

func part1(prog string) int {
	i := 0
	n := len(waypoint)
	var result int
	for _, s := range strings.Split(prog, "") {
		d := strings.Index(waypoint, s)
		if d == i {
			result += n
		} else if d < i {
			result += n - i + d
			i = d
		} else if d > i {
			result += d - i
			i = d
		}
	}
	return result
}

var input = `yrogyrrgyorvgoyoogyygvgoyggggyovogogggryygyggyygvygoorgrovvvrgrgggyoryygovogoogggyygooyyrgoyogroryooogggorgrooygvgooooggvoyogvvrooygyggyygyovoyrryogvrgrrvvggrryyoyoyggoooggogyygvgygyggryggoyoyyrgvoyyyyggyvrvggygggrooogrrryrgoryyrrryyvogggogggvgoogroyyyyrgoryooyyyoogvrgroyryoyyoyrryyogooyvyoogrgygggyogyvyogoyrrgyvogyggorvvvgyorogyvrrgrgogyovryggyvvyvygroryvyrygogvgvvgggrygroogoogrgogyrvyvogrvyogrgyrgggyyroorygoorygyoygoorygrvrogrrggrrvryoggrvyovgrooyoogoryryrroryggogyygoovyyggrrggvyggrrrorgrrvgovrgrrgyryyoyvogyyrggvygoroogvgvyvgvvyogoyrrygyygyrogyogggoyvyooryorovyoggovrooovgyyooyryooyygyygoyvyrrogrggyoroorvgogogyrovvooorgyyrrgvggooryyrrrorogroogvoroyovroggogogygrygooggryogvrgggryyvyooooryrgyyrrorrgrogvrgyrogyoryyvogvovogvoooroorrygrvogyorogyooyroyggrogygvgryrororvgygyygyrgyvryrrgryyyyvgrvoyryvggyooyyvvyroyygvgggoryyrrgoyrvovyryggoroygvyrogoyogvvoygrgvvrggovggrgogggogooorggogygvvyrgvgvyrgrgyoggyvgvyooooggooroyooyyvgrovrgyyoyoovrygvogyorrgoggyyyvgyyyvvoyoyrovyyrvygrogooogyyyrrvygogrvgyoooyygvgoygoyrrggroyvgggggygoggro`
