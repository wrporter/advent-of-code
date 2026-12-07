package main

import (
	"aoc/src/lib/go/aoc"
	"aoc/src/lib/go/v2/geometry"
	"aoc/src/lib/go/v2/mymath"
	"regexp"
	"strings"
)

func part1(input string, _ ...interface{}) interface{} {
	instructions := parse(input)
	locations := make(map[string]geometry.Point)
	target := "SHOVEL"

	dfs(instructions, locations, target)

	shovelLocation := locations[target]
	return shovelLocation.String()
}

func part2(input string, _ ...interface{}) interface{} {
	xs, ys := mymath.NewLinearSystem(), mymath.NewLinearSystem()
	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		if m := rules[0].re.FindStringSubmatch(line); m != nil {
			// A is at x,y  =>  A = (x, y)
			pt := geometry.ToPoint(m[2])
			xs.AddEquation(map[string]float64{m[1]: 1}, float64(pt.X))
			ys.AddEquation(map[string]float64{m[1]: 1}, float64(pt.Y))
		} else if m := rules[1].re.FindStringSubmatch(line); m != nil {
			// A is dx,dy from B  =>  A - B = (dx, dy)
			offset := geometry.ToPoint(m[2])
			xs.AddEquation(map[string]float64{m[1]: 1, m[3]: -1}, float64(offset.X))
			ys.AddEquation(map[string]float64{m[1]: 1, m[3]: -1}, float64(offset.Y))
		} else if m := rules[2].re.FindStringSubmatch(line); m != nil {
			// A is between B and C  =>  2A - B - C = 0
			xs.AddEquation(map[string]float64{m[1]: 2, m[2]: -1, m[3]: -1}, 0)
			ys.AddEquation(map[string]float64{m[1]: 2, m[2]: -1, m[3]: -1}, 0)
		}
	}

	solvedX, solvedY := xs.Solve(), ys.Solve()
	x, okX := solvedX["X"]
	y, okY := solvedY["X"]
	if !okX || !okY {
		return "0,0"
	}
	pt := geometry.Point{X: mymath.Round(x), Y: mymath.Round(y)}
	return pt.String()
}

func dfs(instructions map[string]Instruction, locations map[string]geometry.Point, name string) {
	for _, neighbor := range instructions[name].Neighbors() {
		if _, ok := locations[neighbor]; !ok {
			dfs(instructions, locations, neighbor)
		}
	}

	locations[name] = instructions[name].Resolve(func(name string) geometry.Point {
		return locations[name]
	})
}

type rule struct {
	re    *regexp.Regexp
	build func(m []string) Instruction
}

var rules = []rule{
	{
		re:    regexp.MustCompile(`^([A-Z]+) is at ([+-]?\d+,[+-]?\d+)$`),
		build: func(m []string) Instruction { return At{Point: *geometry.ToPoint(m[2])} },
	},
	{
		re:    regexp.MustCompile(`^([A-Z]+) is ([+-]?\d+,[+-]?\d+) from ([A-Z]+)$`),
		build: func(m []string) Instruction { return From{Target: m[3], Offset: *geometry.ToPoint(m[2])} },
	},
	{
		re:    regexp.MustCompile(`^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`),
		build: func(m []string) Instruction { return Between{A: m[2], B: m[3]} },
	},
}

func parse(input string) map[string]Instruction {
	instructions := make(map[string]Instruction)
	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		for _, r := range rules {
			if m := r.re.FindStringSubmatch(line); m != nil {
				instructions[m[1]] = r.build(m)
				break
			}
		}
	}
	return instructions
}

type Resolver func(name string) geometry.Point

type Instruction interface {
	Resolve(resolve Resolver) geometry.Point
	Neighbors() []string
}

type At struct {
	Point geometry.Point
}

func (a At) Resolve(_ Resolver) geometry.Point {
	return a.Point
}

func (a At) Neighbors() []string {
	return nil
}

type From struct {
	Target string
	Offset geometry.Point
}

func (f From) Resolve(resolve Resolver) geometry.Point {
	base := resolve(f.Target)
	return geometry.Point{X: base.X + f.Offset.X, Y: base.Y + f.Offset.Y}
}

func (f From) Neighbors() []string {
	return []string{f.Target}
}

type Between struct {
	A, B string
}

func (b Between) Resolve(resolve Resolver) geometry.Point {
	pa, pb := resolve(b.A), resolve(b.B)
	return geometry.Point{X: (pa.X + pb.X) / 2, Y: (pa.Y + pb.Y) / 2}
}

func (b Between) Neighbors() []string {
	return []string{b.A, b.B}
}

func main() {
	New().Run(nil, nil)
}

func New() aoc.Solution {
	return aoc.Solution{Year: 2026, Day: 7, Part1: part1, Part2: part2}
}
