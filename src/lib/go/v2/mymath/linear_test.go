package mymath

import (
	"math"
	"testing"
)

func TestLinearSystem_Solve(t *testing.T) {
	t.Run("unique solution", func(t *testing.T) {
		sys := NewLinearSystem()
		// 2x + y = 5
		// x - y = 1
		// => x = 2, y = 1
		sys.AddEquation(map[string]float64{"x": 2, "y": 1}, 5)
		sys.AddEquation(map[string]float64{"x": 1, "y": -1}, 1)

		got := sys.Solve()
		if len(got) != 2 {
			t.Fatalf("expected 2 solved variables, got %d (%v)", len(got), got)
		}
		if math.Abs(got["x"]-2) > 1e-6 || math.Abs(got["y"]-1) > 1e-6 {
			t.Errorf("got x=%v, y=%v; want x=2, y=1", got["x"], got["y"])
		}
	})

	t.Run("partially determined system with redundant equations", func(t *testing.T) {
		sys := NewLinearSystem()
		// a = 10
		// b - c = 5  (b and c are underdetermined)
		// 2a = 20    (redundant)
		// d - b = 3, e - b = 3 => d - e = 0, still underdetermined unless linked
		// 2x - a - a = 0 => x = 10
		sys.AddEquation(map[string]float64{"a": 1}, 10)
		sys.AddEquation(map[string]float64{"b": 1, "c": -1}, 5)
		sys.AddEquation(map[string]float64{"a": 2}, 20)
		sys.AddEquation(map[string]float64{"x": 2, "a": -2}, 0)

		got := sys.Solve()
		if _, ok := got["b"]; ok {
			t.Errorf("expected b to be undetermined, got %v", got["b"])
		}
		if _, ok := got["c"]; ok {
			t.Errorf("expected c to be undetermined, got %v", got["c"])
		}
		if math.Abs(got["a"]-10) > 1e-6 || math.Abs(got["x"]-10) > 1e-6 {
			t.Errorf("got a=%v, x=%v; want a=10, x=10", got["a"], got["x"])
		}
	})
}
