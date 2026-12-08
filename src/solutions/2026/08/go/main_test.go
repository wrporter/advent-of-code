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
		input: `Seed: abcde
Password start: 60
Password length: 8`,
		want1: "dceacbed",
		want2: "edebcaac",
	},
	{
		input: input,
		want1: "hfcwjvcpqhvwjpqh",
		want2: "cwjppcvhfcwjhqhf",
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

func Test_next(t *testing.T) {
	for i, tt := range []struct {
		str  string
		step int
		want interface{}
	}{
		{str: `abcde`, step: 1, want: "abcdea"},
		{str: `abcdea`, step: 2, want: "abcdeacb"},
		{str: `abcdeacb`, step: 3, want: "abcdeacbedc"},
		{str: `abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccd`, step: 11, want: "abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc"},
	} {
		t.Run(fmt.Sprintf("Test_%d", i), func(t *testing.T) {
			if got := next(tt.str, tt.step); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("next() = %v, want %v", got, tt.want)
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
