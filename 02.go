package main

import (
	"fmt"
	"strings"
)

var waypoint = "roygbv"

func main() {
	fmt.Println(part1("roygbv"))     // 11
	fmt.Println(part1("vbgyor"))     // 30
	fmt.Println(part1("vvvvvv"))     // 35
	fmt.Println(part1(input))        // 3769
	fmt.Println(part2("vrvbvg"))     // 33
	fmt.Println(part2("groovyyoyo")) // 55
	fmt.Println(part2(input))        // 6175

}

func part2(prog string) int {
	wp := waypoint
	c := make(map[string]int)
	for i := range len(prog) {
		s := string(prog[i])
		c[s]++
	}

	var result int
	for len(c) != 0 {
		var best string
		var dist int
		wp += waypoint
		for s := range c {
			d := strings.Index(wp, s)
			if d == 0 {
				d += 6
			}
			if d > dist {
				best = s
				dist = d
			}
		}
		// At the same index, it makes a full circle.
		result += dist + (c[best]-1)*6
		delete(c, best)
		wp = wp[dist:]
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
