package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
)

func createLookup(runes []rune) map[rune]map[rune]int {
	// initialize the lookup table
	lt := make(map[rune]map[rune]int)
	// initialize the map for a given starting rune
	cm := make(map[rune]int)

	// grab the length once
	l := len(runes)

	// initialize the lookup table starting at the first rune
	for p, r := range runes {
		if p == 0 {
			// value for the first rune is the length of the entire waypoint string
			cm[r] = l
		} else {
			// for every other rune, it's the distance from the start
			cm[r] = p
		}
	}

	// copy that over to the lookup table against the first rune
	lt[runes[0]] = maps.Clone(cm)

	// calculate the other starting points from that one
	for i := 1; i < len(runes); i++ {
		c := 'a'
		// go through the prior map and shift everything down
		// the new distance 0 is the from point, and gets bumped up to wrap
		for r, d := range cm {
			d -= 1
			if d == 0 {
				d = l
				c = r
			}
			cm[r] = d
		}
		lt[c] = maps.Clone(cm)
	}

	return lt
}

// score a program, using the lookup table calculated ahead of time
func score(p []rune, lt map[rune]map[rune]int) int {
	// initialize the score and the starting rune
	s := 0
	c := 'r'
	// loop through the program
	for i := 0; i < len(p); i++ {
		// score the next step
		s += lt[c][p[i]]
		// move the robot
		c = p[i]
	}
	return s
}

func main() {
	// read in the input program
	d, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	p := []rune(string(d))

	// hard-coded waypoints, though the rest of the code is flexible around this
	waypoints := []rune("roygbv")

	// pre-calculate the lookup table
	lt := createLookup(waypoints)

	// score the program accordingly
	fmt.Printf("Part 1: %d\n", score(p, lt))

	// re-sort the program
	// to get the desirable order, keep the first waypoint, and reverse the remainder
	// to always maximize the distance
	slices.Reverse(waypoints[1:])
	// create a lookup map for the index in that order
	m := make(map[rune]int)
	for i, r := range waypoints {
		m[r] = i
	}
	// and finally sort the program based on those indices
	slices.SortFunc(p, func(a, b rune) int {
		if a == b {
			return 0
		}
		if m[a] < m[b] {
			return -1
		}
		return 1
	})

	// and score it again
	fmt.Printf("Part 2: %d\n", score(p, lt))
}
