package main

import (
	"aoc/src/lib/go/aoc"
	"aoc/src/lib/go/v2/contain"
	"aoc/src/lib/go/v2/geometry"
	"aoc/src/lib/go/v2/myslice"
	"math"
	"strings"
)

const unreachable = math.MaxInt / 4

type doorwayDistances [5][5]int

func newDoorwayDistances() doorwayDistances {
	var distances doorwayDistances
	for _, entrySide := range geometry.Directions {
		for _, exitSide := range geometry.Directions {
			if entrySide != exitSide {
				distances[entrySide][exitSide] = unreachable
			}
		}
	}
	return distances
}

type room struct {
	recursive [][]byte
	mundane   [][]byte
}

func toByteGrid(block string) [][]byte {
	lines := strings.Split(strings.TrimSpace(block), "\n")
	grid := make([][]byte, len(lines))
	for i, line := range lines {
		grid[i] = []byte(line)
	}
	return grid
}

func parseRooms(input string) map[byte]room {
	normalized := strings.ReplaceAll(strings.TrimSpace(input), "\r\n", "\n")
	blocks := strings.Split(normalized, "\n\n\n")
	rooms := make(map[byte]room, len(blocks))

	for _, block := range blocks {
		parts := strings.Split(strings.TrimSpace(block), "\n\n")
		header := strings.TrimSpace(parts[0])
		name := header[strings.IndexByte(header, '"')+1]
		rooms[name] = room{
			recursive: toByteGrid(parts[1]),
			mundane:   toByteGrid(parts[2]),
		}
	}

	return rooms
}

func centerDoorway(size int, side geometry.Direction) geometry.Point {
	mid := size / 2
	switch side {
	case geometry.Up:
		return geometry.Point{X: mid, Y: 0}
	case geometry.Right:
		return geometry.Point{X: size - 1, Y: mid}
	case geometry.Down:
		return geometry.Point{X: mid, Y: size - 1}
	default:
		return geometry.Point{X: 0, Y: mid}
	}
}

func (r room) mundaneDistances() doorwayDistances {
	distances := newDoorwayDistances()
	size := len(r.mundane)

	doorwaySides := make(map[geometry.Point]geometry.Direction, len(geometry.Directions))
	for _, side := range geometry.Directions {
		doorwaySides[centerDoorway(size, side)] = side
	}

	type bfsState struct {
		pos   geometry.Point
		steps int
	}

	for _, entrySide := range geometry.Directions {
		start := centerDoorway(size, entrySide)
		visited := map[geometry.Point]bool{start: true}
		queue := []bfsState{{pos: start, steps: 0}}

		var current bfsState
		for len(queue) > 0 {
			current, queue = contain.Poll(queue)
			if exitSide, ok := doorwaySides[current.pos]; ok && exitSide != entrySide {
				distances[entrySide][exitSide] = current.steps
			}
			for _, dir := range geometry.Directions {
				next := *current.pos.Copy().Move(dir)
				if !myslice.InBounds(r.mundane, next.Y, next.X) || r.mundane[next.Y][next.X] != '.' {
					continue
				}
				if !visited[next] {
					visited[next] = true
					queue = append(queue, bfsState{pos: next, steps: current.steps + 1})
				}
			}
		}
	}

	return distances
}

type pathState struct {
	doorway geometry.Vector
	steps   int
}

func (s pathState) Less(other contain.PriorityQueueItem) bool {
	return s.steps < other.(pathState).steps
}

func doorwayIndex(doorway geometry.Vector, size int) int {
	return (doorway.Y*size+doorway.X)*4 + int(doorway.Direction) - 1
}

func (r room) shortestPathsFrom(prevDistances map[byte]doorwayDistances, entrySide geometry.Direction) [5]int {
	size := len(r.recursive)
	bestSteps := make([]int, 4*size*size)
	for i := range bestSteps {
		bestSteps[i] = unreachable
	}

	pq := contain.NewPriorityQueue()
	start := geometry.Vector{Point: centerDoorway(size, entrySide), Direction: entrySide}
	bestSteps[doorwayIndex(start, size)] = 0
	pq.Push(pathState{doorway: start, steps: 0})

	enqueueIfShorter := func(doorway geometry.Vector, nextSteps int) {
		idx := doorwayIndex(doorway, size)
		if nextSteps < bestSteps[idx] {
			bestSteps[idx] = nextSteps
			pq.Push(pathState{doorway: doorway, steps: nextSteps})
		}
	}

	for pq.Length() > 0 {
		current := pq.Pop().(pathState)
		if current.steps > bestSteps[doorwayIndex(current.doorway, size)] {
			continue
		}

		deployedRoom := r.recursive[current.doorway.Y][current.doorway.X]
		for _, exitSide := range geometry.Directions {
			if exitSide == current.doorway.Direction {
				continue
			}
			if crossingSteps := prevDistances[deployedRoom][current.doorway.Direction][exitSide]; crossingSteps < unreachable {
				enqueueIfShorter(geometry.Vector{Point: current.doorway.Point, Direction: exitSide}, current.steps+crossingSteps)
			}
		}

		neighbor := current.doorway.Copy().Move().Rotate(180)
		if myslice.InBounds(r.recursive, neighbor.Y, neighbor.X) {
			enqueueIfShorter(*neighbor, current.steps+1)
		}
	}

	var distances [5]int
	for _, exitSide := range geometry.Directions {
		target := geometry.Vector{Point: centerDoorway(size, exitSide), Direction: exitSide}
		distances[exitSide] = bestSteps[doorwayIndex(target, size)]
	}
	return distances
}

func (r room) expandDistances(prevDistances map[byte]doorwayDistances) doorwayDistances {
	var distances doorwayDistances
	for _, entrySide := range []geometry.Direction{geometry.Up, geometry.Right, geometry.Down} {
		distances[entrySide] = r.shortestPathsFrom(prevDistances, entrySide)
	}
	// Paths are undirected, so Left-to-side distances mirror side-to-Left.
	for _, side := range geometry.Directions {
		if side != geometry.Left {
			distances[geometry.Left][side] = distances[side][geometry.Left]
		}
	}
	return distances
}

func solve(input string, expansions int) int {
	rooms := parseRooms(input)

	distances := make(map[byte]doorwayDistances, len(rooms))
	for name, r := range rooms {
		distances[name] = r.mundaneDistances()
	}

	for range expansions {
		expanded := make(map[byte]doorwayDistances, len(rooms))
		for name, r := range rooms {
			expanded[name] = r.expandDistances(distances)
		}
		distances = expanded
	}

	return rooms['T'].shortestPathsFrom(distances, geometry.Left)[geometry.Right]
}

func part1(input string, _ ...interface{}) interface{} {
	return solve(input, 8)
}

func part2(input string, _ ...interface{}) interface{} {
	return "🌲 Merry Christmas!"
}

func main() {
	New().Run(nil, nil)
}

func New() aoc.Solution {
	return aoc.Solution{Year: 2026, Day: 12, Part1: part1, Part2: part2}
}
