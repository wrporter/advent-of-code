package main

import (
	"aoc/src/lib/go/aoc"
	"strings"
)

func part1(input string, _ ...interface{}) interface{} {
	grid := strings.Split(input, "\n")
	squares := 0

	for y, row := range grid {
		for x, char := range row {
			if char == '#' {
				for size := 1; size < len(row)-x && size < len(grid)-y; size++ {
					if grid[y][x+size] == '#' &&
						grid[y+size][x] == '#' &&
						grid[y+size][x+size] == '#' {
						squares++
					}
				}
			}
		}
	}

	return squares
}

func part2(input string, _ ...interface{}) interface{} {
	grid := strings.Split(input, "\n")
	squares := 0

	for y, row := range grid {
		for x, char := range row {
			if char == '#' {
				for dy := 1; dy <= x && y+dy < len(grid); dy++ {
					for dx := 0; y+dy+dx < len(grid) && x+dx < len(row); dx++ {
						if grid[y+dy][x+dx] == '#' &&
							grid[y+dy+dx][x+dx-dy] == '#' &&
							grid[y+dx][x-dy] == '#' {
							squares++
						}
					}
				}
			}
		}
	}

	return squares
}

func main() {
	New().Run(nil, nil)
}

func New() aoc.Solution {
	return aoc.Solution{Year: 2026, Day: 3, Part1: part1, Part2: part2}
}
