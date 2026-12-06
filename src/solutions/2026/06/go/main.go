package main

import (
	"aoc/src/lib/go/aoc"
	"aoc/src/lib/go/convert"
	"aoc/src/lib/go/v2/geometry"
	"strings"
)

func part1(input string, _ ...interface{}) interface{} {
	g := newGrid(input)
	center := geometry.NewPoint(g.edgeLength/2, g.edgeLength/2)
	return g.lightAt(center)
}

func part2(input string, args ...interface{}) interface{} {
	targetID := args[0].(int)
	anchorCoords := args[1].(map[int]string)

	g := newGrid(input)
	anchors := parseAnchors(g, anchorCoords)
	align := findAlignment(anchors)

	return align(g.coord(targetID)).String()
}

type grid struct {
	distFromCornerA []int
	distFromCornerB []int
	edgeLength      int
}

func newGrid(input string) grid {
	graph := parseGraph(input)
	corners := findCorners(graph)

	cornerA := corners[0]
	distFromCornerA := getDistances(graph, cornerA)

	cornerB := closestCorner(corners[1:], distFromCornerA)
	distFromCornerB := getDistances(graph, cornerB)

	return grid{
		distFromCornerA: distFromCornerA,
		distFromCornerB: distFromCornerB,
		edgeLength:      distFromCornerA[cornerB],
	}
}

// With cornerA at (0, 0) and cornerB at (0, edgeLength):
// distFromCornerA = x + y, distFromCornerB = x + (edgeLength - y)
func (g grid) coord(id int) *geometry.Point {
	return geometry.NewPoint(
		(g.distFromCornerA[id]+g.distFromCornerB[id]-g.edgeLength)/2,
		(g.distFromCornerA[id]-g.distFromCornerB[id]+g.edgeLength)/2,
	)
}

func (g grid) lightAt(target *geometry.Point) int {
	for id, dist := range g.distFromCornerA {
		if dist >= 0 && g.coord(id).Equals(target) {
			return id
		}
	}
	return -1
}

type anchor struct {
	local  *geometry.Point
	target *geometry.Point
}

var squareSymmetries = [8]func(*geometry.Point) *geometry.Point{
	func(p *geometry.Point) *geometry.Point { return geometry.NewPoint(p.X, p.Y) },
	func(p *geometry.Point) *geometry.Point { return geometry.NewPoint(p.X, -p.Y) },
	func(p *geometry.Point) *geometry.Point { return geometry.NewPoint(-p.X, p.Y) },
	func(p *geometry.Point) *geometry.Point { return geometry.NewPoint(-p.X, -p.Y) },
	func(p *geometry.Point) *geometry.Point { return geometry.NewPoint(p.Y, p.X) },
	func(p *geometry.Point) *geometry.Point { return geometry.NewPoint(p.Y, -p.X) },
	func(p *geometry.Point) *geometry.Point { return geometry.NewPoint(-p.Y, p.X) },
	func(p *geometry.Point) *geometry.Point { return geometry.NewPoint(-p.Y, -p.X) },
}

func parseAnchors(g grid, anchorCoords map[int]string) []anchor {
	anchors := make([]anchor, 0, len(anchorCoords))
	for id, coord := range anchorCoords {
		anchors = append(anchors, anchor{
			local:  g.coord(id),
			target: geometry.ToPoint(coord),
		})
	}
	return anchors
}

func findAlignment(anchors []anchor) func(*geometry.Point) *geometry.Point {
	for _, orient := range squareSymmetries {
		offset := geometry.NewPoint(anchors[0].target.Diff(orient(anchors[0].local)))
		if matchesAll(anchors[1:], orient, offset) {
			return func(p *geometry.Point) *geometry.Point {
				return orient(p).Add(offset)
			}
		}
	}
	return nil
}

func matchesAll(anchors []anchor, orient func(*geometry.Point) *geometry.Point, offset *geometry.Point) bool {
	for _, a := range anchors {
		if !orient(a.local).Add(offset).Equals(a.target) {
			return false
		}
	}
	return true
}

func parseGraph(input string) [][]int {
	var graph [][]int

	addEdge := func(u, v int) {
		maxNode := max(u, v)
		if maxNode >= len(graph) {
			graph = append(graph, make([][]int, maxNode-len(graph)+1)...)
		}

		graph[u] = append(graph[u], v)
		graph[v] = append(graph[v], u)
	}

	for _, line := range strings.Split(input, "\n") {
		parts := strings.Split(line, "-")

		id := convert.StringToInt(parts[0])
		for _, neighbor := range convert.ToIntsV2(strings.Split(parts[1], ",")) {
			addEdge(id, neighbor)
		}
	}

	return graph
}

func findCorners(graph [][]int) []int {
	var corners []int
	for id, neighbors := range graph {
		if len(neighbors) == 2 {
			corners = append(corners, id)
		}
	}
	return corners
}

func closestCorner(corners []int, dist []int) int {
	closest := corners[0]
	for _, corner := range corners[1:] {
		if dist[corner] < dist[closest] {
			closest = corner
		}
	}
	return closest
}

func getDistances(graph [][]int, start int) []int {
	distance := make([]int, len(graph))
	for i := range distance {
		distance[i] = -1
	}
	distance[start] = 0
	queue := make([]int, 1, len(graph))
	queue[0] = start

	for head := 0; head < len(queue); head++ {
		current := queue[head]
		for _, neighbor := range graph[current] {
			if distance[neighbor] == -1 {
				distance[neighbor] = distance[current] + 1
				queue = append(queue, neighbor)
			}
		}
	}

	return distance
}

func main() {
	New().Run(nil, []interface{}{2026, map[int]string{
		1: "47,30",
		2: "29,59",
		3: "56,35",
	}})
}

func New() aoc.Solution {
	return aoc.Solution{Year: 2026, Day: 6, Part1: part1, Part2: part2}
}
