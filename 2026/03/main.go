package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
)

type Coordinate struct {
	X, Y int
}

type Trees struct {
	rows map[int]map[int]struct{}
	cols map[int]map[int]struct{}
}

func newTrees() Trees {
	t := Trees{}
	t.rows = make(map[int]map[int]struct{})
	t.cols = make(map[int]map[int]struct{})

	return t
}

func (t Trees) Add(c Coordinate) {
	if _, ok := t.rows[c.Y]; !ok {
		t.rows[c.Y] = make(map[int]struct{})
	}
	if _, ok := t.cols[c.X]; !ok {
		t.cols[c.X] = make(map[int]struct{})
	}

	t.rows[c.Y][c.X] = struct{}{}
	t.cols[c.X][c.Y] = struct{}{}
}

func (t Trees) InRow(y int) []Coordinate {
	if _, ok := t.rows[y]; !ok {
		return make([]Coordinate, 0)
	}
	inRow := make([]Coordinate, 0)
	for _, x := range slices.Collect(maps.Keys(t.rows[y])) {
		inRow = append(inRow, Coordinate{X: x, Y: y})
	}
	return inRow
}

func (t Trees) InCol(x int) []Coordinate {
	if _, ok := t.cols[x]; !ok {
		return make([]Coordinate, 0)
	}
	inCol := make([]Coordinate, 0)
	for _, y := range slices.Collect(maps.Keys(t.cols[x])) {
		inCol = append(inCol, Coordinate{X: x, Y: y})
	}
	return inCol
}

func (t Trees) Exists(c Coordinate) bool {
	if _, ok := t.cols[c.X]; !ok {
		return false
	}
	if _, ok := t.rows[c.Y]; !ok {
		return false
	}
	_, ok := t.cols[c.X][c.Y]
	return ok
}

func (t Trees) AsSlice() []Coordinate {
	locs := make([]Coordinate, 0)
	for y, cols := range t.rows {
		for x := range cols {
			locs = append(locs, Coordinate{x, y})
		}
	}
	return locs
}

func readFile(fname string) Trees {
	file, _ := os.Open(fname)

	defer file.Close()

	t := newTrees()

	scanner := bufio.NewScanner(file)
	row := 0
	for scanner.Scan() {
		cells := []rune(scanner.Text())
		for col := 0; col < len(cells); col++ {
			if cells[col] == '#' {
				t.Add(Coordinate{X: col, Y: row})
			}
		}
		row++
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return t
}

func main() {
	trees := readFile("input.txt")

	// find all squares. test each tree as a top-left corner
	// in a square with point A top-left, B..D are clockwise
	squares := 0
	for _, A := range trees.AsSlice() {
		// get all the other trees in that row
		for _, B := range trees.InRow(A.Y) {
			// only consider Bs that are to the right of A
			if B.X > A.X {
				// get all the trees in B's column
				for _, C := range trees.InCol(B.X) {
					// only consider Cs that are the same distance from B as B is from A
					if C.Y-B.Y == B.X-A.X {
						// check for D
						if trees.Exists(Coordinate{X: A.X, Y: C.Y}) {
							// D exists, this is a square
							squares++
						}
					}
				}
			}
		}
	}

	fmt.Printf("Part 1: %d\n", squares)

	// find all rotated squares. test each pair of trees
	rotated := 0
	for _, A := range trees.AsSlice() {
		// pair A with all other trees
		for _, B := range trees.AsSlice() {
			// make sure A is not B
			if A.X == B.X && A.Y == B.Y {
				continue
			}
			// calculate the slope
			dx := A.X - B.X
			dy := A.Y - B.Y
			// rotate that edge and check if the resulting C and D points exist
			C := Coordinate{X: A.X - dy, Y: A.Y + dx}
			D := Coordinate{X: B.X - dy, Y: B.Y + dx}
			if trees.Exists(C) && trees.Exists(D) {
				rotated++
			}
			// rotate the other way, check for existence
			C = Coordinate{X: A.X + dy, Y: A.Y - dx}
			D = Coordinate{X: B.X + dy, Y: B.Y - dx}
			if trees.Exists(C) && trees.Exists(D) {
				rotated++
			}
		}
	}
	// eliminate all the double counted rotated squares
	rotated /= 8

	fmt.Printf("Part 2: %d\n", rotated)
}
