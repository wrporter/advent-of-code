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
		input: `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`,
		want1: 16,
		want2: 29,
	},
	{
		input: `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`,
		want1: 31,
		want2: 16,
	},
	{
		input: input,
		want1: 8101,
		want2: 1628,
	},
}

func Test_getMinInstructions(t *testing.T) {
	var tests = []struct {
		input string
		want  string
	}{
		{
			input: "rgbrgbrgbr",
			want:  "rgb",
		},
		{
			input: "?rv",
			want:  "vr",
		},
		{
			input: "o??v???y",
			want:  "ovyvo",
		},
		{
			input: "??bg?v??",
			want:  "bvbg",
		},
		{
			input: "??b?????",
			want:  "b",
		},
		{
			input: "???",
			want:  "r",
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("Test_%d", i), func(t *testing.T) {
			if got := getMinInstructions(tt.input); len(got) != len(tt.want) || !isMatch(tt.input, got) {
				t.Errorf("getMinInstructions() = %v (len %d), want len %d matching %v", got, len(got), len(tt.want), tt.input)
			}
		})
	}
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
