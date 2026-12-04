package main

import (
	"fmt"
	"reflect"
	"testing"
)

var (
	s     = New()
	input = s.ReadInputFromTests()
)

var tests = []struct {
	input string
	args1 []interface{}
	args2 []interface{}
	want1 interface{}
	want2 interface{}
}{
	{
		input: `#...#
.....
.....
.....
#...#`,
		want1: 1,
		want2: 1,
	},
	{
		input: `.#..#
.....
.....
.#..#
.....`,
		want1: 1,
		want2: 1,
	},
	{
		input: `.....
.....
.##..
.##..
.....`,
		want1: 1,
		want2: 1,
	},
	{
		input: `#.###
.##.#
##.##
.#.#.
.##.#`,
		want1: 1,
		want2: 5,
	},
	{
		input: `#####
#####
#####
#####
#####`,
		want1: 30,
		want2: 50,
	},
	{
		input: `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`,
		want1: 5,
		want2: 6,
	},
	{
		input: `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`,
		want1: 0,
		want2: 6,
	},
	{
		input: input,
		want1: 267,
		want2: 893,
	},
}

func Test_Part1(t *testing.T) {
	for i, tt := range tests {
		t.Run(fmt.Sprintf("Test_%d", i), func(t *testing.T) {
			if got := s.Part1(tt.input, tt.args1...); !reflect.DeepEqual(got, tt.want1) {
				t.Errorf("Part1() = %v, want %v", got, tt.want1)
			}
		})
	}
}

func Test_Part2(t *testing.T) {
	for i, tt := range tests {
		t.Run(fmt.Sprintf("Test_%d", i), func(t *testing.T) {
			if got := s.Part2(tt.input, tt.args2...); !reflect.DeepEqual(got, tt.want2) {
				t.Errorf("Part2() = %v, want %v", got, tt.want2)
			}
		})
	}
}

func BenchmarkSolution_Part1(b *testing.B) {
	for i := 0; i < b.N; i++ {
		s.Part1(input)
	}
}

func BenchmarkSolution_Part2(b *testing.B) {
	for i := 0; i < b.N; i++ {
		s.Part2(input)
	}
}
