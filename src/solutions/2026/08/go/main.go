package main

import (
	"aoc/src/lib/go/aoc"
	"aoc/src/lib/go/mystrings"
	"math"
	"strconv"
	"strings"
)

func part1(input string, _ ...interface{}) interface{} {
	seed, passwordStart, passwordLength := parse(input)

	str := seed
	for step := 1; len(str) < passwordStart+passwordLength; step++ {
		str = next(str, step)
	}

	return str[passwordStart-1 : passwordStart+passwordLength-1]
}

func part2(input string, _ ...interface{}) interface{} {
	seed, passwordStart, passwordLength := parse(input)

	var out strings.Builder
	start := int64(passwordStart) + 100000000000000 - 1
	for offset := int64(0); offset < int64(passwordLength); offset++ {
		out.WriteByte(charAt(seed, start+offset))
	}

	return out.String()
}

func charAt(seed string, idx int64) byte {
	seedLen := int64(len(seed))
	for idx >= seedLen {
		d := idx - seedLen

		m := int64((math.Sqrt(float64(8*d+1)) - 1) / 2)
		for (m+1)*(m+2)/2 <= d {
			m++
		}
		for m*(m+1)/2 > d {
			m--
		}

		n := m + 1
		k := d - m*(m+1)/2
		idx = (2*n - 2) - k
	}
	return seed[idx]
}

func parse(input string) (string, int, int) {
	lines := strings.Split(input, "\n")
	seedParts := strings.Split(lines[0], ": ")
	seed := seedParts[1]

	passwordStartParts := strings.Split(lines[1], ": ")
	passwordStartStr := passwordStartParts[1]
	passwordStart, _ := strconv.Atoi(passwordStartStr)

	passwordLengthParts := strings.Split(lines[2], ": ")
	passwordLengthStr := passwordLengthParts[1]
	passwordLength, _ := strconv.Atoi(passwordLengthStr)
	return seed, passwordStart, passwordLength
}

func next(str string, step int) string {
	start := step - 1
	end := step + step - 1
	result := str + mystrings.Reverse(str[start:end])
	return result
}

func main() {
	New().Run(nil, nil)
}

func New() aoc.Solution {
	return aoc.Solution{Year: 2026, Day: 8, Part1: part1, Part2: part2}
}
