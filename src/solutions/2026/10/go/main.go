package main

import (
	"aoc/src/lib/go/aoc"
	"aoc/src/lib/go/v2/geometry"
	"math"
	"strings"
)

func part1(input string, _ ...interface{}) interface{} {
	gridStrings := strings.Split(input, "\n\n")
	grids := make([][]string, len(gridStrings))
	for i, gridString := range gridStrings {
		grids[i] = strings.Split(gridString, "\n")
	}

	product := 1
	for _, grid := range grids {
		sum := 0

		for y, row := range grid {
			for x, cell := range row {
				if cell == '@' {
					start := geometry.NewPoint(x, y)
					queue := []struct {
						steps int
						point *geometry.Point
					}{{0, start}}
					seen := make(map[geometry.Point]bool)

					for len(queue) > 0 {
						current := queue[0]
						queue = queue[1:]
						seen[*current.point] = true

						if grid[current.point.Y][current.point.X] == 'S' {
							sum += current.steps
							break
						}

						for _, direction := range geometry.Directions {
							next := current.point.Copy().Move(direction)
							if next.X < 0 || next.Y < 0 || next.X >= len(grid[0]) || next.Y >= len(grid) {
								continue
							}
							if grid[next.Y][next.X] == '#' {
								continue
							}
							if seen[*next] {
								continue
							}
							queue = append(queue, struct {
								steps int
								point *geometry.Point
							}{current.steps + 1, next})
						}
					}
				}
			}
		}

		product *= sum
	}

	return product
}

const maxRobots = 16

type robotState [maxRobots]uint16

type robotGraph struct {
	n     int
	start uint16
	goal  uint16
	next  [][4]uint16
	prev  [][4][]uint16
	dist  []uint16
}

type pairHeuristic struct {
	i, j int
	nj   int
	dist []uint16
}

var cardinalDirs = [4][2]int{
	{0, -1},
	{1, 0},
	{0, 1},
	{-1, 0},
}

func buildRobotGraph(grid []string, startX, startY int) robotGraph {
	h := len(grid)
	w := len(grid[0])
	cellID := make(map[[2]int]uint16)
	coords := [][2]int{{startX, startY}}
	cellID[[2]int{startX, startY}] = 0

	var goal uint16
	for idx := 0; idx < len(coords); idx++ {
		c := coords[idx]
		if grid[c[1]][c[0]] == 'S' {
			goal = uint16(idx)
		}
		for _, d := range cardinalDirs {
			nx, ny := c[0]+d[0], c[1]+d[1]
			if nx < 0 || ny < 0 || nx >= w || ny >= h || grid[ny][nx] == '#' {
				continue
			}
			key := [2]int{nx, ny}
			if _, ok := cellID[key]; !ok {
				cellID[key] = uint16(len(coords))
				coords = append(coords, key)
			}
		}
	}

	n := len(coords)
	next := make([][4]uint16, n)
	prev := make([][4][]uint16, n)
	for u, c := range coords {
		for dir, d := range cardinalDirs {
			nx, ny := c[0]+d[0], c[1]+d[1]
			v := uint16(u)
			if nx >= 0 && ny >= 0 && nx < w && ny < h && grid[ny][nx] != '#' {
				v = cellID[[2]int{nx, ny}]
			}
			next[u][dir] = v
			prev[v][dir] = append(prev[v][dir], uint16(u))
		}
	}

	dist := make([]uint16, n)
	for i := range dist {
		dist[i] = math.MaxUint16
	}
	dist[goal] = 0
	queue := []uint16{goal}
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		for dir := 0; dir < 4; dir++ {
			v := next[u][dir]
			if dist[v] == math.MaxUint16 {
				dist[v] = dist[u] + 1
				queue = append(queue, v)
			}
		}
	}

	return robotGraph{
		n:     n,
		start: 0,
		goal:  goal,
		next:  next,
		prev:  prev,
		dist:  dist,
	}
}

func buildPairHeuristic(robots []robotGraph, i, j int) pairHeuristic {
	ri, rj := robots[i], robots[j]
	ni, nj := ri.n, rj.n
	dist := make([]uint16, ni*nj)
	for idx := range dist {
		dist[idx] = math.MaxUint16
	}

	goalIdx := int(ri.goal)*nj + int(rj.goal)
	dist[goalIdx] = 0
	queue := make([]int, 1, ni*nj)
	queue[0] = goalIdx

	for head := 0; head < len(queue); head++ {
		idx := queue[head]
		u := idx / nj
		v := idx % nj
		nextDist := dist[idx] + 1

		for dir := 0; dir < 4; dir++ {
			for _, pu := range ri.prev[u][dir] {
				row := int(pu) * nj
				for _, pv := range rj.prev[v][dir] {
					pIdx := row + int(pv)
					if dist[pIdx] == math.MaxUint16 {
						dist[pIdx] = nextDist
						queue = append(queue, pIdx)
					}
				}
			}
		}
	}

	return pairHeuristic{i: i, j: j, nj: nj, dist: dist}
}

func solveRegionBroadcast(grid []string) int {
	var robots []robotGraph
	for y, row := range grid {
		for x, cell := range row {
			if cell == '@' {
				robots = append(robots, buildRobotGraph(grid, x, y))
			}
		}
	}

	k := len(robots)
	if k == 0 {
		return 0
	}

	var startState, goalState robotState
	for i, r := range robots {
		startState[i] = r.start
		goalState[i] = r.goal
	}

	var pairs []pairHeuristic
	for i := 0; i < k; i++ {
		for j := i + 1; j < k; j++ {
			if robots[i].n*robots[j].n <= 20000 {
				pairs = append(pairs, buildPairHeuristic(robots, i, j))
			}
		}
	}

	allPairsCovered := k >= 2 && len(pairs) == k*(k-1)/2
	heuristic := func(s robotState) int {
		best := 0
		for _, p := range pairs {
			d := p.dist[int(s[p.i])*p.nj+int(s[p.j])]
			if d == math.MaxUint16 {
				return -1
			}
			if int(d) > best {
				best = int(d)
			}
		}
		if !allPairsCovered {
			for i := 0; i < k; i++ {
				d := robots[i].dist[s[i]]
				if d == math.MaxUint16 {
					return -1
				}
				if int(d) > best {
					best = int(d)
				}
			}
		}
		return best
	}

	type queueItem struct {
		s robotState
		g int
	}

	h0 := heuristic(startState)
	if h0 < 0 {
		return 0
	}

	gScore := map[robotState]int{startState: 0}
	buckets := make([][]queueItem, h0+1)
	buckets[h0] = append(buckets[h0], queueItem{s: startState, g: 0})

	for minF := h0; minF < len(buckets); {
		for minF < len(buckets) && len(buckets[minF]) == 0 {
			minF++
		}
		if minF >= len(buckets) {
			break
		}

		bucket := buckets[minF]
		cur := bucket[len(bucket)-1]
		buckets[minF] = bucket[:len(bucket)-1]

		if cur.g != gScore[cur.s] {
			continue
		}
		if cur.s == goalState {
			return cur.g
		}

		ng := cur.g + 1
		for dir := 0; dir < 4; dir++ {
			var ns robotState
			for i := 0; i < k; i++ {
				ns[i] = robots[i].next[cur.s[i]][dir]
			}
			if ns == cur.s {
				continue
			}
			if oldG, ok := gScore[ns]; ok && ng >= oldG {
				continue
			}
			nh := heuristic(ns)
			if nh < 0 {
				continue
			}
			gScore[ns] = ng
			nf := ng + nh
			if nf >= len(buckets) {
				grown := make([][]queueItem, nf+1)
				copy(grown, buckets)
				buckets = grown
			}
			buckets[nf] = append(buckets[nf], queueItem{s: ns, g: ng})
		}
	}

	return 0
}

func part2(input string, _ ...interface{}) interface{} {
	gridStrings := strings.Split(input, "\n\n")
	product := 1
	for _, gridString := range gridStrings {
		grid := strings.Split(gridString, "\n")
		product *= solveRegionBroadcast(grid)
	}
	return product
}

func main() {
	New().Run(nil, nil)
}

func New() aoc.Solution {
	return aoc.Solution{Year: 2026, Day: 10, Part1: part1, Part2: part2}
}
