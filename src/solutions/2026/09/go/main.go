package main

import (
	"aoc/src/lib/go/aoc"
	"aoc/src/lib/go/convert"
	"aoc/src/lib/go/geometry"
	"slices"
	"strings"
)

const (
	allTiles    = "|-F7LJ"
	damaged     = '.'
	obstruction = '#'
	anyLoop     = 0
)

var tileDirections = map[rune][2]geometry.Direction{
	'|': {geometry.Up, geometry.Down},
	'-': {geometry.Left, geometry.Right},
	'F': {geometry.Down, geometry.Right},
	'7': {geometry.Down, geometry.Left},
	'L': {geometry.Up, geometry.Right},
	'J': {geometry.Up, geometry.Left},
}

var printTime = map[rune]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

type board [][]rune

func part1(input string, _ ...interface{}) interface{} {
	b := parseBoard(input)
	b.deduce(anyLoop)
	return b.score()
}

func part2(input string, _ ...interface{}) interface{} {
	b := parseBoard(input)
	totalTraces := len(b)*len(b[0]) - strings.Count(input, string(obstruction))
	solved, ok := b.solve(totalTraces)
	if !ok {
		panic("no valid single-loop solution found")
	}
	return solved.score()
}

func (b board) solve(totalTraces int) (board, bool) {
	point, candidates, ok := b.deduce(totalTraces)
	if !ok || len(candidates) == 0 {
		return b, ok
	}
	for _, tile := range candidates {
		next := b.clone()
		next[point.Y][point.X] = tile
		if solved, ok := next.solve(totalTraces); ok {
			return solved, true
		}
	}
	return nil, false
}

func (b board) deduce(totalTraces int) (branchPoint geometry.Point, branchCandidates []rune, valid bool) {
	for changed := true; changed; {
		changed = false
		branchCandidates = nil
		for y := range b {
			for x := range b[y] {
				if b[y][x] != damaged {
					continue
				}
				point := geometry.NewPoint(x, y)
				candidates := b.candidates(point, totalTraces)
				if len(candidates) == 0 {
					return branchPoint, nil, false
				}
				if len(candidates) == 1 {
					b[y][x] = candidates[0]
					changed = true
				} else if branchCandidates == nil || len(candidates) < len(branchCandidates) {
					branchPoint = point
					branchCandidates = candidates
				}
			}
		}
	}
	return branchPoint, branchCandidates, true
}

func (b board) candidates(point geometry.Point, totalTraces int) []rune {
	var valid []rune
	for _, tile := range allTiles {
		if b.canPlace(point, tile, totalTraces) {
			valid = append(valid, tile)
		}
	}
	return valid
}

func (b board) canPlace(point geometry.Point, tile rune, totalTraces int) bool {
	for _, dir := range geometry.Directions {
		neighbor := b.at(point.Move(dir))
		if neighbor != damaged && connects(tile, dir) != connects(neighbor, opposite(dir)) {
			return false
		}
	}
	return totalTraces == anyLoop || !b.closesSubLoop(point, tile, totalTraces)
}

func (b board) closesSubLoop(point geometry.Point, tile rune, totalTraces int) bool {
	directions := tileDirections[tile]
	for i, dir := range directions {
		neighborPos := point.Move(dir)
		if b.at(neighborPos) == damaged {
			continue
		}
		otherNeighbor := point.Move(directions[1-i])
		end, chainLen := b.followChain(neighborPos, opposite(dir))
		if end == point && chainLen+1 < totalTraces {
			return true
		}
		if end == otherNeighbor && b.at(otherNeighbor) == damaged && chainLen+2 < totalTraces {
			return true
		}
	}
	return false
}

func (b board) followChain(point geometry.Point, from geometry.Direction) (geometry.Point, int) {
	length := 0
	for {
		directions, ok := tileDirections[b.at(point)]
		if !ok {
			return point, length
		}
		length++
		next := directions[0]
		if next == from {
			next = directions[1]
		}
		point = point.Move(next)
		from = opposite(next)
	}
}

func connects(tile rune, dir geometry.Direction) bool {
	directions, ok := tileDirections[tile]
	return ok && (directions[0] == dir || directions[1] == dir)
}

func opposite(dir geometry.Direction) geometry.Direction {
	return dir.Rotate(180)
}

func parseBoard(input string) board {
	return convert.ToRuneGrid(strings.Split(strings.TrimSpace(input), "\n"))
}

func (b board) at(point geometry.Point) rune {
	if point.Y < 0 || point.Y >= len(b) || point.X < 0 || point.X >= len(b[0]) {
		return obstruction
	}
	return b[point.Y][point.X]
}

func (b board) clone() board {
	cloned := make(board, len(b))
	for y, row := range b {
		cloned[y] = slices.Clone(row)
	}
	return cloned
}

func (b board) score() int {
	total := 0
	for y, row := range b {
		for x, tile := range row {
			if base, ok := printTime[tile]; ok {
				total += base * (1 + y + 1000*x)
			}
		}
	}
	return total
}

func main() {
	New().Run(nil, nil)
}

func New() aoc.Solution {
	return aoc.Solution{Year: 2026, Day: 9, Part1: part1, Part2: part2}
}
