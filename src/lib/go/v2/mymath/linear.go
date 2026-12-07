package mymath

import "math"

const linearEpsilon = 1e-9

// LinearEquation represents a linear equation of the form:
// c1*v1 + c2*v2 + ... = Result.
type LinearEquation struct {
	Coeffs map[string]float64
	Result float64
}

// LinearSystem represents a system of linear equations over named variables.
type LinearSystem struct {
	equations []LinearEquation
}

func NewLinearSystem() *LinearSystem {
	return &LinearSystem{}
}

// AddEquation adds an equation (sum of coeffs[var]*var = result) to the system.
func (s *LinearSystem) AddEquation(coeffs map[string]float64, result float64) {
	clean := make(map[string]float64, len(coeffs))
	for variable, coeff := range coeffs {
		if math.Abs(coeff) > linearEpsilon {
			clean[variable] = coeff
		}
	}
	s.equations = append(s.equations, LinearEquation{
		Coeffs: clean,
		Result: result,
	})
}

// Solve uses Gauss-Jordan elimination to solve the system and returns a map of
// every variable whose value is uniquely determined.
func (s *LinearSystem) Solve() map[string]float64 {
	rows := make([]LinearEquation, len(s.equations))
	for i, eq := range s.equations {
		coeffs := make(map[string]float64, len(eq.Coeffs))
		for k, v := range eq.Coeffs {
			coeffs[k] = v
		}
		rows[i] = LinearEquation{Coeffs: coeffs, Result: eq.Result}
	}

	for i := range rows {
		pivot := pickPivot(rows[i].Coeffs)
		if pivot == "" {
			continue
		}

		// Scale the pivot row so the pivot variable has coefficient 1.
		scale := rows[i].Coeffs[pivot]
		for v := range rows[i].Coeffs {
			rows[i].Coeffs[v] /= scale
		}
		rows[i].Result /= scale

		// Eliminate the pivot variable from all other rows.
		for j := range rows {
			if j == i {
				continue
			}
			factor, ok := rows[j].Coeffs[pivot]
			if !ok {
				continue
			}
			for v, c := range rows[i].Coeffs {
				rows[j].Coeffs[v] -= factor * c
				if math.Abs(rows[j].Coeffs[v]) < linearEpsilon {
					delete(rows[j].Coeffs, v)
				}
			}
			rows[j].Result -= factor * rows[i].Result
		}
	}

	solution := make(map[string]float64)
	for _, row := range rows {
		if len(row.Coeffs) == 1 {
			for variable := range row.Coeffs {
				solution[variable] = row.Result
			}
		}
	}
	return solution
}

func pickPivot(coeffs map[string]float64) string {
	pivot := ""
	best := 0.0
	for variable, coeff := range coeffs {
		if mag := math.Abs(coeff); mag > best || (mag == best && variable < pivot) {
			best = mag
			pivot = variable
		}
	}
	return pivot
}
