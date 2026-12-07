package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Position struct {
	x, y int
}

type Relative struct {
	relativeTo string
	dx, dy     int
}

type Halfway struct {
	x, y string
}

func parseCoordinate(c string) (int, int) {
	fields := strings.Split(c, ",")
	x, _ := strconv.Atoi(fields[0])
	y, _ := strconv.Atoi(fields[1])
	return x, y
}

func readFile(fname string) (map[string]Position, map[string]Relative, map[string]Halfway) {
	file, _ := os.Open(fname)

	defer file.Close()

	positions := make(map[string]Position)
	relatives := make(map[string]Relative)
	halfways := make(map[string]Halfway)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		// parse the one line into space separated fields
		fields := strings.Fields(scanner.Text())
		// parse based on type of information
		if fields[2] == "at" {
			x, y := parseCoordinate(fields[3])
			positions[fields[0]] = Position{x: x, y: y}
		} else if fields[3] == "from" {
			dx, dy := parseCoordinate(fields[2])
			relatives[fields[0]] = Relative{dx: dx, dy: dy, relativeTo: fields[4]}
		} else if fields[2] == "between" {
			halfways[fields[0]] = Halfway{x: fields[3], y: fields[5]}
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return positions, relatives, halfways
}

func retrievePosition(p string, rs map[string]Relative, hs map[string]Halfway) (Relative, Halfway, bool, bool) {
	if r, ok := rs[p]; ok {
		return r, Halfway{}, true, false
	}
	if h, ok := hs[p]; ok {
		return Relative{}, h, false, true
	}
	return Relative{}, Halfway{}, false, false
}

func resolve(goal string, resolved map[string]Position, relatives map[string]Relative, halfways map[string]Halfway) Position {
	// simple queue of coordinates that need to be resolved
	queue := make([]string, 0)
	// seed with the shovel
	queue = append(queue, goal)

	// work the queue while there's coordinates to resolve
	for len(queue) > 0 {
		// pop the coordinate to resolve
		current := queue[0]
		queue = queue[1:]
		if _, ok := resolved[current]; ok {
			continue
		}

		// check what it is
		r, h, rb, hb := retrievePosition(current, relatives, halfways)
		if rb {
			// it's relative. check if we can directly resolve it
			if p, ok := resolved[r.relativeTo]; ok {
				resolved[current] = Position{x: p.x + r.dx, y: p.y + r.dy}
				continue
			}
			queue = append(queue, r.relativeTo, current)
			continue
		}
		if hb {
			// it's halfway between things. check if we can directly resolve those
			h1, h1_ok := resolved[h.x]
			h2, h2_ok := resolved[h.y]

			if h1_ok && h2_ok {
				resolved[current] = Position{
					x: int((h1.x + h2.x) / 2),
					y: int((h1.y + h2.y) / 2),
				}
				continue
			}

			if !h1_ok {
				queue = append(queue, h.x)
			}

			if !h2_ok {
				queue = append(queue, h.y)
			}
			queue = append(queue, current)
			continue
		}
	}

	return resolved[goal]
}

func main() {
	resolved, relatives, halfways := readFile("input.txt")

	shovel := resolve("SHOVEL", resolved, relatives, halfways)
	fmt.Printf("Part 1: (%d, %d)\n", shovel.x, shovel.y)

	// this does not work for part 2, and i'm not writing a symbolic solver
	// or gaussian elimination with back-tracking in go from scratch
}
