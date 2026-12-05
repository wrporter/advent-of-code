package main

import (
	"aoc/src/lib/go/aoc"
	"aoc/src/lib/go/convert"
	"strconv"
	"strings"
)

func part1(input string, _ ...interface{}) interface{} {
	return solve(input, 3, -1)
}

func part2(input string, _ ...interface{}) interface{} {
	return solve(input, -1, 9999)
}

func solve(input string, maxPresses, maxValue int) int {
	type state struct {
		value   int
		presses int
	}

	buttons := parseButtons(input)
	seen := map[int]bool{0: true}
	queue := []state{{value: 0, presses: 0}}
	sum := 0

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if maxPresses >= 0 && cur.presses >= maxPresses {
			continue
		}

		for _, btn := range buttons {
			next := btn(cur.value)

			if (maxValue >= 0 && next > maxValue) || seen[next] {
				continue
			}

			seen[next] = true
			sum += next

			queue = append(queue, state{value: next, presses: cur.presses + 1})
		}
	}

	return sum
}

type button func(int) int

func parseButtons(input string) []button {
	fields := strings.Fields(input)
	buttons := make([]button, 0, len(fields))

	for _, field := range fields {
		inner := field[1 : len(field)-1]

		switch {
		case inner[0] == '*':
			n := convert.StringToInt(inner[1:])
			buttons = append(buttons, func(v int) int { return v * n })
		case inner[0] == '/':
			n := convert.StringToInt(inner[1:])
			buttons = append(buttons, func(v int) int { return v / n })
		case inner == "oct":
			buttons = append(buttons, func(v int) int {
				return convert.StringToInt(strconv.FormatInt(int64(v), 8))
			})
		case inner == "bksp":
			buttons = append(buttons, func(v int) int { return v / 10 })
		case strings.Contains(inner, "->"):
			from, to, _ := strings.Cut(inner, "->")
			buttons = append(buttons, func(v int) int {
				return convert.StringToInt(strings.ReplaceAll(strconv.Itoa(v), from, to))
			})
		default:
			buttons = append(buttons, func(v int) int {
				return convert.StringToInt(strconv.Itoa(v) + inner)
			})
		}
	}
	return buttons
}

func main() {
	New().Run(nil, nil)
}

func New() aoc.Solution {
	return aoc.Solution{Year: 2026, Day: 5, Part1: part1, Part2: part2}
}
