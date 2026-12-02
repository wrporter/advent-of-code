package main

import (
	"aoc/src/lib/go/aoc"
)

var colors = map[rune]int{
	'g': 0,
	'b': 1,
	'v': 2,
	'r': 3,
	'o': 4,
	'y': 5,
}

func part1(input string, _ ...interface{}) interface{} {
	current := 'r'
	distance := 0

	for _, next := range input {
		distance += dist(current, next)
		current = next
	}

	return distance
}

func part2(input string, _ ...interface{}) interface{} {
	total := map[rune]int{
		'r': 0,
		'o': 0,
		'y': 0,
		'g': 0,
		'b': 0,
		'v': 0,
	}

	for _, c := range input {
		total[c]++
	}

	distance := 0
	current := 'r'
	used := map[rune]bool{
		'r': false,
		'o': false,
		'y': false,
		'g': false,
		'b': false,
		'v': false,
	}

	for !allUsed(used, total) {
		distance += dist(current, current) * (total[current] - 1)
		used[current] = true

		maxDistance := 0
		next := current
		for c, isUsed := range used {
			nextDistance := dist(current, c)
			if !isUsed && total[c] > 0 && nextDistance > maxDistance {
				maxDistance = nextDistance
				next = c
			}
		}

		distance += dist(current, next)
		current = next
	}

	return distance
}

func allUsed(used map[rune]bool, total map[rune]int) bool {
	for c, v := range used {
		if !v && total[c] > 0 {
			return false
		}
	}
	return true
}

func dist(a, b rune) int {
	if colors[b] <= colors[a] {
		return colors[b] - colors[a] + 6
	}
	return colors[b] - colors[a]
}

func main() {
	New().Run(nil, nil)
}

func New() aoc.Solution {
	return aoc.Solution{Year: 2026, Day: 2, Part1: part1, Part2: part2}
}
