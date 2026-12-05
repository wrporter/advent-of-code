package main

import (
	"aoc/src/lib/go/aoc"
	"strings"
)

var colors = "roygbv"

func part1(input string, _ ...interface{}) interface{} {
	barcodes := strings.Split(input, "\n")
	total := 0

	for _, barcode := range barcodes {
		instruction := getMinInstructions(barcode)
		total += len(instruction)
	}

	return total
}

func getMinInstructions(barcode string) string {
	return getMinInstructionsRec(barcode, "", "", 0)
}

func getMinInstructionsRec(barcode string, instructions string, min string, i int) string {
	if len(instructions) > len(barcode) || (min != "" && len(instructions) >= len(min)) {
		return min
	}

	for ; i < len(barcode); i++ {
		color := barcode[i]
		if color == '?' {
			for _, candidate := range colors {
				next := instructions + string(candidate)
				if isMatch(barcode, next) {
					return next
				}
				result := getMinInstructionsRec(barcode, next, min, i+1)
				if len(result) > 0 && (len(result) < len(min) || min == "") {
					min = result
				}
			}
			return min
		}

		instructions += string(color)

		if isMatch(barcode, instructions) {
			return instructions
		}
	}

	return min
}

func isMatch(barcode string, instructions string) bool {
	match := true
	for i := 0; match && i < len(barcode); i += len(instructions) {
		for j := 0; match && j < len(instructions) && i+j < len(barcode); j++ {
			if barcode[i+j] != instructions[j] && barcode[i+j] != '?' {
				match = false
			}
		}
	}
	return match
}

func part2(input string, _ ...interface{}) interface{} {
	barcode := strings.ReplaceAll(input, "\n", "")
	return getMinInstructions2(barcode)
}

func getMinInstructions2(barcode string) int {
	for length := 1; length <= len(barcode); length++ {
		if isValidPeriod(barcode, length) {
			return length
		}
	}
	return len(barcode)
}

func isValidPeriod(barcode string, length int) bool {
	for r := 0; r < length; r++ {
		var expected byte
		for i := r; i < len(barcode); i += length {
			color := barcode[i]
			if color == '?' {
				continue
			}

			if expected == 0 {
				expected = color
			} else if color != expected {
				return false
			}
		}
	}
	return true
}

func main() {
	New().Run(nil, nil)
}

func New() aoc.Solution {
	return aoc.Solution{Year: 2026, Day: 4, Part1: part1, Part2: part2}
}
