package main

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

// read in the file, returning a map that counts how often
// each integer encountered in the file occurred
func readFile(fname string) map[int]int {
	file, _ := os.Open(fname)

	defer file.Close()

	counts := make(map[int]int)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		// convert the line to an integer
		num, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(err)
		}
		// check if it's been seen before
		_, ok := counts[num]
		// either increase the count, or set it to 1 for a new number
		if ok {
			counts[num]++
		} else {
			counts[num] = 1
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return counts
}

// get the product of a slice of integers
func product(nums []int) int {
	p := 1
	for _, num := range nums {
		p *= num
	}
	return p
}

func main() {
	// get the counts from the file
	counts := readFile("input.txt")
	// get the unique numbers
	nums := slices.Collect(maps.Keys(counts))
	// sort them by their counts, ascending
	slices.SortFunc(nums, func(a, b int) int {
		return cmp.Compare(counts[a], counts[b])
	})

	// make sure there's at least 3 items
	if len(nums) < 3 {
		panic("less than three items")
	}

	// get the product of the last 3
	part1 := product(nums[len(nums)-3:])
	// and the product of the first 3
	part2 := product(nums[0:3])

	fmt.Printf("Part 1: %d\nPart 2: %d\n", part1, part2)
}
