// A simple linear equation solver with integer coefficients

// Solves small systems of linear equations and reports
// which variables are uniquely determined (Forced) and which are not (Free).
//
// # Usage (e.g. with Values being Float)
// for: xc - y = 3 and 2x = 4
//	res, err := SolveAll([]Equation{
//		{Coefs: map[string]Value{"x": 1, "y": -1, RHS: Float(3)},
//		{Coefs: map[string]Value{"x": 2, RHS: Float(4)},
//	})
//	// → res.Forced == {x: 2, y: 5}
//
// Arithmetic runs on the Value interface, so callers can plug in exact
// rationals or any other number type
// The solver tries to avoid non-integer divisions and overflows by normalizing
// the equations after ewach pivot pass, that is multiplying or dividing the
// whole equations.

// # Known limits
//
// Free variables are reported as a set, not parametrized: for x-y=a the
// solver says both a, y are Free rather than x = y + a.
//
// Example: Values as float64
// type Float float64
// 
// func (a Float) Sub(b Value) Value { return Float(a - b.(Float)) }
// func (a Float) Mul(n int) Value   { return Float(a * Float(n)) }
// func (a Float) Div(n int) Value   { return Float(a / Float(n)) }
// func (a Float) Neg() Value        { return Float(-a) }
// func (a Float) IsZero() bool      { return a == 0 }
// func (a Float) String() string    { return strconv.FormatFloat(float64(a), 'g', -1, 64) }

package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

// ErrContradiction is returned when the system has no solution
// (some equation reduces to 0 = k with k != 0).
var ErrContradiction = errors.New("no solution")

// Value is the arithmetic the solver runs on. Implement it for your own
// number types (rationals, big.Int, ...); all Values in one system must
// be the same implementation. Coefficients stay int: elimination only
// multiplies and subtracts them, so they never leave the integers.
// GCD() is optional: for Values that cannot be divided freely, for instance
// having integer fields, returns the greater possible divider
type Value interface {
	Sub(Value) Value
	Mul(int) Value
	Div(int) Value
	Neg() Value
	IsZero() bool
	String() string
	GCD() int
}

// Equation is one linear equation: sum of Coef[var]*var == RHS.
// A variable absent from Coefs has coefficient 0.
type Equation struct {
	Coefs map[string]int
	RHS   Value
}

// Result partitions the variables of a system.
type Result struct {
	Forced map[string]Value
	Free   []string
}

type pivotStep struct {
	eq     Equation
	target string
}

// SolveAll eliminates variables until every equation has at most one,
// solves those, then walks the recorded pivots backwards to recover the
// eliminated variables. A variable is Forced only when uniquely
// determined; everything else is Free.
func SolveAll(eqs []Equation) (Result, error) {
	work := copyEquations(eqs)
	for i := range work {		// avoid overflows
		work[i] = normalizeEquation(work[i])
	}
	var pivots []pivotStep

	for {
		target, ok := pickTarget(work)
		if !ok {
			break
		}
		pivotIdx := slices.IndexFunc(work, func(eq Equation) bool { return eq.Coefs[target] != 0 })
		pivot := work[pivotIdx]
		next := make([]Equation, 0, len(work)-1)
		for i, eq := range work {
			if i == pivotIdx {
				continue
			}
			if e, keep := eliminateWith(eq, pivot, target); keep {
				next = append(next, e)
			}
		}
		pivots = append(pivots, pivotStep{eq: pivot, target: target})
		work = next
	}

	result := Result{Forced: make(map[string]Value)}
	for _, eq := range work {
		vars := slices.Sorted(maps.Keys(eq.Coefs))
		switch len(vars) {
		case 0:
			if !eq.RHS.IsZero() {
				return Result{}, fmt.Errorf("%w: %s = 0", ErrContradiction, eq.RHS)
			}
		case 1:
			result.Forced[vars[0]] = eq.RHS.Div(eq.Coefs[vars[0]])
		default:
			// every variable here appears in no other equation: all free
		}
	}

	for i := len(pivots) - 1; i >= 0; i-- {
		p := pivots[i]
		sum := p.eq.RHS
		known := true
		for w, c := range p.eq.Coefs {
			if w == p.target {
				continue
			}
			v, ok := result.Forced[w]
			if !ok {
				known = false
				break
			}
			sum = sum.Sub(v.Mul(c))
		}
		if known {
			result.Forced[p.target] = sum.Div(p.eq.Coefs[p.target])
		}
	}

	seen := make(map[string]bool)
	for _, eq := range eqs {
		for v := range eq.Coefs {
			seen[v] = true
		}
	}
	for v := range seen {
		if _, ok := result.Forced[v]; !ok {
			result.Free = append(result.Free, v)
		}
	}
	slices.Sort(result.Free)
	return result, nil
}

// pickTarget returns the alphabetically first variable that appears in
// at least two equations, or false when every variable is isolated.
func pickTarget(eqs []Equation) (string, bool) {
	count := make(map[string]int)
	for _, eq := range eqs {
		for v, c := range eq.Coefs {
			if c != 0 {
				count[v]++
			}
		}
	}
	var best string
	found := false
	for v, n := range count {
		if n >= 2 && (!found || v < best) {
			best, found = v, true
		}
	}
	return best, found
}

// eliminateWith removes target from eq using pivot:
// new_coef[w] = c_v*d_w - d_v*c_w, new_rhs = c_v*rhs2 - d_v*rhs.
// keep is false when the result is the vacuous 0 = 0.
// TODO guard from overflow of out.Coefs[w] and out.RHS
func eliminateWith(eq, pivot Equation, target string) (Equation, bool) {
	cv := pivot.Coefs[target]
	dv := eq.Coefs[target]
	if dv == 0 {
		return copyEquation(eq), true
	}
	out := Equation{Coefs: make(map[string]int)}
	for w, c := range eq.Coefs {
		if w == target {
			continue
		}
		if nv := cv*c - dv*pivot.Coefs[w]; nv != 0 {
			out.Coefs[w] = nv
		}
	}
	for w, pc := range pivot.Coefs {
		if w == target {
			continue
		}
		if _, done := eq.Coefs[w]; done {
			continue
		}
		if nv := -dv * pc; nv != 0 {
			out.Coefs[w] = nv
		}
	}
	out.RHS = eq.RHS.Mul(cv).Sub(pivot.RHS.Mul(dv))
	if len(out.Coefs) == 0 && out.RHS.IsZero() {
		return Equation{}, false
	}
	return normalizeEquation(out), true
}

func copyEquations(eqs []Equation) []Equation {
	out := make([]Equation, 0, len(eqs))
	for _, eq := range eqs {
		out = append(out, copyEquation(eq))
	}
	return out
}

func copyEquation(eq Equation) Equation {
	c := Equation{Coefs: make(map[string]int, len(eq.Coefs)), RHS: eq.RHS}
	for v, coef := range eq.Coefs {
		if coef != 0 {
			c.Coefs[v] = coef
		}
	}
	return c
}

// gcd of two ints, handling negatives
func gcdInt(a, b int) int {
	if a < 0 { a = -a }
	if b < 0 { b = -b }
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// Optional interface: Value implementations with integer components can
// report the gcd of those components, so normalization knows they divide evenly.
type gcdValue interface {
	GCD() int
}

func normalizeEquation(eq Equation) Equation {
	if len(eq.Coefs) == 0 {
		return eq
	}
	g := 0
	for _, c := range eq.Coefs {
		g = gcdInt(g, c)
	}
	if g <= 1 {
		return eq
	}
	if gv, ok := eq.RHS.(gcdValue); ok {
		g = gcdInt(g, gv.GCD())
	}
	if g <= 1 {
		return eq
	}
	for v, c := range eq.Coefs {
		eq.Coefs[v] = c / g
	}
	eq.RHS = eq.RHS.Div(g)
	return eq
}
