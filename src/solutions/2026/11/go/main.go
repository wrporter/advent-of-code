package main

import (
	"aoc/src/lib/go/aoc"
	"aoc/src/lib/go/convert"
	"cmp"
	"regexp"
	"slices"
	"strings"
)

const targetItem = 2026

var regexes = map[string]*regexp.Regexp{
	"add":       regexp.MustCompile(`acc = acc \+ (-?\d+)`),
	"subtract":  regexp.MustCompile(`acc = (-?\d+) - acc`),
	"condition": regexp.MustCompile(`if acc ([<>]) (-?\d+)`),
}

type operation int

const (
	opAdd operation = iota
	opSub
)

type condition int

const (
	condNone condition = iota
	condLess
	condGreater
)

type interval struct {
	lo, hi int
}

func (iv interval) len() int {
	return iv.hi - iv.lo + 1
}

type instruction struct {
	op   operation
	x    int
	cond condition
	y    int
}

func (ins instruction) matches(acc int) bool {
	switch ins.cond {
	case condLess:
		return acc < ins.y
	case condGreater:
		return acc > ins.y
	default:
		return true
	}
}

func (ins instruction) apply(acc int) int {
	if !ins.matches(acc) {
		return acc
	}
	if ins.op == opSub {
		return ins.x - acc
	}
	return acc + ins.x
}

func (ins instruction) invert(iv interval) interval {
	if ins.op == opSub {
		return interval{ins.x - iv.hi, ins.x - iv.lo}
	}
	return interval{iv.lo - ins.x, iv.hi - ins.x}
}

func (ins instruction) constrain(iv interval, wantMatch bool) (interval, bool) {
	switch {
	case ins.cond == condLess && wantMatch:
		iv.hi = min(iv.hi, ins.y-1)
	case ins.cond == condLess && !wantMatch:
		iv.lo = max(iv.lo, ins.y)
	case ins.cond == condGreater && wantMatch:
		iv.lo = max(iv.lo, ins.y+1)
	case ins.cond == condGreater && !wantMatch:
		iv.hi = min(iv.hi, ins.y)
	}
	return iv, iv.lo <= iv.hi
}

func (ins instruction) appendPreimages(dst []interval, iv interval) []interval {
	if ins.cond == condNone {
		return append(dst, ins.invert(iv))
	}
	if notTaken, ok := ins.constrain(iv, false); ok {
		dst = append(dst, notTaken)
	}
	if taken, ok := ins.constrain(ins.invert(iv), true); ok {
		dst = append(dst, taken)
	}
	return dst
}

func parseInstructions(input string) []instruction {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	instrs := make([]instruction, 0, len(lines))
	for _, line := range lines {
		var ins instruction
		if m := regexes["condition"].FindStringSubmatch(line); m != nil {
			if m[1] == "<" {
				ins.cond = condLess
			} else {
				ins.cond = condGreater
			}
			ins.y = convert.StringToInt(m[2])
		}
		if m := regexes["add"].FindStringSubmatch(line); m != nil {
			ins.op = opAdd
			ins.x = convert.StringToInt(m[1])
		} else if m := regexes["subtract"].FindStringSubmatch(line); m != nil {
			ins.op = opSub
			ins.x = convert.StringToInt(m[1])
		} else {
			continue
		}
		instrs = append(instrs, ins)
	}
	return instrs
}

func mergeIntervals(ivs []interval) []interval {
	if len(ivs) <= 1 {
		return ivs
	}
	slices.SortFunc(ivs, func(a, b interval) int {
		return cmp.Compare(a.lo, b.lo)
	})
	merged := ivs[:1]
	for _, iv := range ivs[1:] {
		last := &merged[len(merged)-1]
		if iv.lo <= last.hi+1 {
			last.hi = max(last.hi, iv.hi)
		} else {
			merged = append(merged, iv)
		}
	}
	return merged
}

func part1(input string, _ ...interface{}) interface{} {
	acc := targetItem
	for _, ins := range parseInstructions(input) {
		acc = ins.apply(acc)
	}
	return acc
}

func part2(input string, _ ...interface{}) interface{} {
	intervals := []interval{{targetItem, targetItem}}

	for _, ins := range slices.Backward(parseInstructions(input)) {
		next := make([]interval, 0, len(intervals)*2)
		for _, iv := range intervals {
			next = ins.appendPreimages(next, iv)
		}
		intervals = mergeIntervals(next)
	}

	count := 0
	for _, iv := range intervals {
		count += iv.len()
	}
	return count
}

func main() {
	New().Run(nil, nil)
}

func New() aoc.Solution {
	return aoc.Solution{Year: 2026, Day: 11, Part1: part1, Part2: part2}
}
