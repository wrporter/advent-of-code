package main

import (
	"aoc/src/lib/go/aoc"
	"aoc/src/lib/go/convert"
	"cmp"
	"slices"
	"strings"

	"maps"
)

type Pair struct {
	Key   int
	Value int
}

func part1(input string, _ ...interface{}) interface{} {
	counts := make(map[int]*Pair)
	values := convert.ToIntsV2(strings.Split(input, "\n"))
	for _, value := range values {
		if _, ok := counts[value]; !ok {
			counts[value] = &Pair{Key: value, Value: 0}
		} else {
			counts[value].Value += 1
		}
	}

	sorted := slices.SortedFunc(maps.Values(counts), func(a, b *Pair) int {
		return cmp.Compare(b.Value, a.Value)
	})

	return sorted[0].Key * sorted[1].Key * sorted[2].Key
}

func part2(input string, _ ...interface{}) interface{} {
	counts := make(map[int]*Pair)
	values := convert.ToIntsV2(strings.Split(input, "\n"))
	for _, value := range values {
		if _, ok := counts[value]; !ok {
			counts[value] = &Pair{Key: value, Value: 0}
		} else {
			counts[value].Value += 1
		}
	}

	sorted := slices.SortedFunc(maps.Values(counts), func(a, b *Pair) int {
		return cmp.Compare(a.Value, b.Value)
	})

	return sorted[0].Key * sorted[1].Key * sorted[2].Key
}

func main() {
	New().Run(nil, nil)
}

func New() aoc.Solution {
	return aoc.Solution{Year: 2026, Day: 1, Part1: part1, Part2: part2}
}
