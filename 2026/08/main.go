package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func readFile(fname string) (seed string, start, length int) {
	file, _ := os.Open(fname)

	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if fields[0] == "Seed:" {
			seed = fields[1]
		} else if fields[1] == "start:" {
			start, _ = strconv.Atoi(fields[2])
		} else if fields[1] == "length:" {
			length, _ = strconv.Atoi(fields[2])
		}

	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return seed, start, length
}

func getPos(seed string, pos int64) rune {
	runes := []rune(seed)
	l := int64(len(runes))
	for pos >= l {
		i := int64(1)
		for {
			prev := l + (i-1)*i/2
			if pos < prev+i {
				offset := pos - prev
				pos = 2*i - 2 - offset
				break
			}
			i++
		}
	}
	return runes[pos]
}

func main() {
	seed, start, length := readFile("input.txt")

	// do it naively, who knows what part 2 is
	seedAsRunes := []rune(seed)
	extended := make([]rune, 0)
	for i := range len(seed) {
		extended = append(extended, seedAsRunes[i])
	}

	i := 1
	for {
		sub := slices.Clone(extended[i-1 : i-1+i])
		slices.Reverse(sub)
		extended = append(extended, sub...)
		if len(extended) > start+length {
			break
		}
		i++
	}
	fmt.Printf("Part 1: %s\n", string(extended[start-1:start-1+length]))

	// yeah, okay
	// do it the smart way, which took way too long to figure out on paper
	offset := int64(100_000_000_000_000)
	pwd := make([]rune, length)
	for i := range length {
		pwd[i] = getPos(seed, int64(start)-1+offset+int64(i))
	}
	fmt.Printf("Part 2: %s\n", string(pwd))
}
