package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
)

type offset struct {
	x, y int
}

func readFile(fname string) [][]rune {
	file, _ := os.Open(fname)

	defer file.Close()

	board := make([][]rune, 0)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		board = append(board, []rune(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return board
}

func candidateSet(board [][]rune, x, y int) map[rune]struct{} {
	possible := make(map[rune]struct{})
	for _, r := range []rune("|-F7LJ") {
		possible[r] = struct{}{}
	}

	// conditions for detecting edges
	top_edge := y == 0
	bottom_edge := y == len(board)-1
	left_edge := x == 0
	right_edge := x == len(board[y])-1

	// remove the pieces that can't be on the edges the cell is on, if any
	if top_edge {
		for _, r := range []rune("|LJ") {
			delete(possible, r)
		}
	}
	if bottom_edge {
		for _, r := range []rune("|F7") {
			delete(possible, r)
		}
	}
	if left_edge {
		for _, r := range []rune("-7J") {
			delete(possible, r)
		}
	}
	if right_edge {
		for _, r := range []rune("-FL") {
			delete(possible, r)
		}
	}

	// track the neighbors in a map
	// use offsets (x, y) as keys
	neighbors := make(map[offset]rune)
	if !top_edge {
		neighbors[offset{0, -1}] = board[y-1][x]
	}
	if !bottom_edge {
		neighbors[offset{0, 1}] = board[y+1][x]
	}
	if !left_edge {
		neighbors[offset{-1, 0}] = board[y][x-1]
	}
	if !right_edge {
		neighbors[offset{1, 0}] = board[y][x+1]
	}

	for o, r := range neighbors {
		switch o {
		case offset{0, -1}:
			// top
			if r == '|' || r == 'F' || r == '7' {
				for _, d := range []rune("-F7") {
					delete(possible, d)
				}
			}
			if r == '-' || r == 'L' || r == 'J' || r == '#' {
				for _, d := range []rune("|LJ") {
					delete(possible, d)
				}
			}
		case offset{0, 1}:
			// bottom
			if r == '|' || r == 'L' || r == 'J' {
				for _, d := range []rune("-LJ") {
					delete(possible, d)
				}
			}
			if r == '-' || r == 'F' || r == '7' || r == '#' {
				for _, d := range []rune("|F7") {
					delete(possible, d)
				}
			}
		case offset{1, 0}:
			// right
			if r == '|' || r == 'L' || r == 'F' || r == '#' {
				for _, d := range []rune("-FL") {
					delete(possible, d)
				}
			}
			if r == '-' || r == 'J' || r == '7' {
				for _, d := range []rune("|J7") {
					delete(possible, d)
				}
			}
		case offset{-1, 0}:
			// left
			if r == '|' || r == 'J' || r == '7' || r == '#' {
				for _, d := range []rune("-J7") {
					delete(possible, d)
				}
			}
			if r == '-' || r == 'L' || r == 'F' {
				for _, d := range []rune("|LF") {
					delete(possible, d)
				}
			}
		}
	}

	return possible
}

func solve(board [][]rune) [][]rune {
	foundMatch := true

	// keep trying to fill a cell
	for foundMatch {
		// assume we can't
		foundMatch = false
		// walk the board
		for y := range len(board) {
			for x := range len(board[y]) {
				cell := board[y][x]

				// cell is already known
				if cell != '.' {
					continue
				}

				possible := candidateSet(board, x, y)
				if len(possible) == 1 {
					// yay, we found the only possible filler for the cell
					match := slices.Collect(maps.Keys(possible))[0]
					board[y][x] = match
					foundMatch = true
				}
			}
		}
	}

	return board
}

func score(board [][]rune) int64 {
	vals := map[rune]int64{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}

	score := int64(0)
	for y := range len(board) {
		for x := range len(board[y]) {
			score += (int64(1) + int64(y) + int64(x)*1000) * vals[board[y][x]]
		}
	}
	return score
}

func printBoard(board [][]rune) {
	for _, line := range board {
		fmt.Printf("%s\n", string(line))
	}
}

func main() {
	board := readFile("input.txt")
	deduced := solve(board)
	fmt.Printf("Part 1: %d\n", score(deduced))

}
