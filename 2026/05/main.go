package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// a button has an action
type Action interface {
	Apply(current int) int
}

// the button just implements its action
type Button struct {
	Action Action
}

// and it can be pressed, applying the function
func (b Button) Press(current int) int {
	if b.Action == nil {
		return current
	}
	return b.Action.Apply(current)
}

// [A]
type AppendButton struct {
	Literal int
}

func (a AppendButton) Apply(current int) int {
	new := current*10 + a.Literal
	if new >= 10000 {
		return current
	}
	return new
}

// [*A]
type MultiplyButton struct {
	Factor int
}

func (m MultiplyButton) Apply(current int) int {
	new := current * m.Factor
	if new >= 10000 {
		return current
	}
	return new
}

// [/A]
type DivideButton struct {
	Divisor int
}

func (d DivideButton) Apply(current int) int {
	return current / d.Divisor
}

// [A->B]
type ReplaceButton struct {
	A, B string
}

func (r ReplaceButton) Apply(current int) int {
	s := strconv.Itoa(current)
	s = strings.ReplaceAll(s, r.A, r.B)
	i, _ := strconv.Atoi(s)
	return i
}

// [oct]
type OctalButton struct{}

func (o OctalButton) Apply(current int) int {
	oct, _ := strconv.Atoi(strconv.FormatInt(int64(current), 8))
	if oct >= 10000 {
		return current
	}
	return oct
}

// [bksp]
type BackspaceButton struct{}

func (b BackspaceButton) Apply(current int) int {
	s := strconv.Itoa(current)
	i, _ := strconv.Atoi(s[:len(s)-1])
	return i
}

func readFile(fname string) []Button {
	file, _ := os.Open(fname)

	defer file.Close()

	buttons := make([]Button, 0)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		// parse the one line into space separated fields
		fields := strings.Fields(scanner.Text())
		// step through them
		for _, field := range fields {
			// take out the brackets around the function
			field = strings.ReplaceAll(field, "[", "")
			field = strings.ReplaceAll(field, "]", "")
			// parse the function
			if field == "bksp" {
				buttons = append(buttons, Button{Action: BackspaceButton{}})
			} else if field == "oct" {
				buttons = append(buttons, Button{Action: OctalButton{}})
			} else if field[0] == '*' {
				factor, _ := strconv.Atoi(field[1:])
				buttons = append(buttons, Button{MultiplyButton{Factor: factor}})
			} else if field[0] == '/' {
				divisor, _ := strconv.Atoi(field[1:])
				buttons = append(buttons, Button{DivideButton{Divisor: divisor}})
			} else if strings.Contains(field, "->") {
				ab := strings.Split(field, "->")
				buttons = append(buttons, Button{ReplaceButton{A: ab[0], B: ab[1]}})
			} else {
				// must be an integer literal to append
				i, _ := strconv.Atoi(field)
				buttons = append(buttons, Button{AppendButton{Literal: i}})
			}
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return buttons
}

func main() {
	// read all the buttons from the input
	buttons := readFile("input.txt")

	// collect all the outputs as unique numbers
	outputs := make(map[int]struct{})
	// pushing just one button
	for _, a := range buttons {
		first := 0
		first = a.Press(first)
		outputs[first] = struct{}{}
		// pushing the second button
		for _, b := range buttons {
			second := b.Press(first)
			outputs[second] = struct{}{}
			// pushing the third button
			for _, c := range buttons {
				third := c.Press(second)
				outputs[third] = struct{}{}
			}
		}
	}
	// and sum all those
	part1 := 0
	for i := range outputs {
		part1 += i
	}
	fmt.Printf("Part 1: %d\n", part1)

	// do a BFS on the reachable state space
	// can always reach 0
	reachable := make(map[int]struct{})
	// simple queue of outputs to explore as just a list, starting with 0
	queue := []int{0}
	// while there's still new reachable numbers
	for len(queue) > 0 {
		// pop number to explore
		current := queue[0]
		queue = queue[1:]
		// push all the buttons
		for _, b := range buttons {
			next := b.Press(current)
			// no change => over four digits, terminate this branch
			if next == current {
				continue
			}
			// have we seen this output before?
			if _, seen := reachable[next]; !seen {
				// no, record it, and add it to the queue to explore
				reachable[next] = struct{}{}
				queue = append(queue, next)
			}
		}
	}

	// and sum all those
	part2 := 0
	for i := range reachable {
		part2 += i
	}
	fmt.Printf("Part 2: %d\n", part2)
}
