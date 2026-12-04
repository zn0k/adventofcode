package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func readFile(fname string) [][]rune {
	file, _ := os.Open(fname)

	defer file.Close()

	barcodes := make([][]rune, 0)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		barcodes = append(barcodes, []rune(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return barcodes
}

func checkMatch(candidate, target []rune, l int) bool {
	// go through the entire target
	for i := 0; i < len(target); i++ {
		// check if the wrapped corresponding rune in the candidate matches
		if candidate[i%l] != target[i] {
			// that's fine if we're targeting anything
			if target[i] != '?' {
				// not a match
				return false
			}
		}
	}
	return true
}

func shortestMatch(target, alphabet []rune) int {
	// go through the possible lengths of matches, starting with just one character
	for length := 1; length <= len(target); length++ {
		// allocate a pattern of this candidate length, and assume it's possible
		pattern := make([]rune, length)
		possible := true

		// step through this candidate pattern for as long as it's possible
		for i := 0; i < length && possible == true; i++ {
			// variable for the next required rune
			var required rune
			// mark whether we've found a hard requirement for a rune in this position yet
			hasRequired := false

			// check whether each position in the target that will correspond to a rune
			// in the candidate pattern actually matches
			for k := i; k < len(target); k += length {
				if target[k] == '?' {
					// wildcard, that's fine
					continue
				}
				if !hasRequired {
					// we dont' have a hard requirement yet, and the current position in the target
					// is not a wildcard. set a requirement
					required = target[k]
					hasRequired = true
				} else if required != target[k] {
					// we already had a hard requirement in this position, we're not at a wildcard,
					// and the requirement does not match. this is not a possible candidate
					possible = false
					break
				}
			}
			// did we find a hard requirement
			if hasRequired {
				// yes, record it
				pattern[i] = required
			} else {
				// wildcards all around, just use the first letter from the possible alphabet
				pattern[i] = alphabet[0]
			}
		}

		// check that what we have actually matches
		if possible && checkMatch(pattern, target, length) {
			// it does, we're done, return this minimum length
			return length
		}
	}
	return 0
}

func main() {
	// read in all the barcodes
	barcodes := readFile("input.txt")

	// the possible alphabet for wildcards
	alphabet := []rune("roygbv")
	// add up all the shortest possible instructions for all barcodes
	part1 := 0
	for _, b := range barcodes {
		part1 += shortestMatch(b, alphabet)
	}
	fmt.Printf("Part 1: %d\n", part1)

	// just concat all the barcodes into one long one
	barcode := slices.Concat(barcodes...)
	// and find the shortest match
	fmt.Printf("Part 2: %d\n", shortestMatch(barcode, alphabet))
}
