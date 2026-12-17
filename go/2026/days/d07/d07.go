// Adventofcode 2026, d07, in go. https://adventofcode.com/2026/day/07
// Arguments: -1: use solve part 1 of the problem, default is the second one
// the input file name: default: input,RESULT1,RESULT2.test
// TEST: -1 example 10185_13797
// TEST: example2 3_2
// TEST: example3 5_3
// And any file named input-DESCRIPTION,RESULT1,RESULT2.test containing an input

// I print the results as X_Y instead of X,Y because my test scripts cannot
// handle commas in results.

// Input properties:

package main

import (
	"fmt"
	"regexp"
)

// Implementation:
type PVal struct{ Point }

func (v PVal) Sub(w Value) Value { return PVal{v.Point.Sub(w.(PVal).Point)} }
func (v PVal) Mul(n int) Value   { return PVal{v.Point.Mul(n)} }
func (v PVal) Div(n int) Value   {
	// Trying to do non-integer divisions should never happen
	if n  > 1 && v.Point.x % n != 0 {
		panic(fmt.Sprintf("Div of %v by %d", v.Point, n))
	}
	return PVal{v.Point.Div(n)}
}
func (v PVal) Neg() Value        { return PVal{v.Point.Neg()} }
func (v PVal) IsZero() bool      { return v.Point.IsZero() }
func (v PVal) GCD() int          {	return gcdInt(v.x, v.y) }

//////////// Options parsing & exec parts

func main() {
	ExecOptionsString(2, NoXtraOpts, part1, part2)
}

//////////// Part 1 & 2 are similar

func part1(lines []string) (res string) {
	return part(lines, "SHOVEL")
}

func part2(lines []string) (res string) {
	return part(lines, "X")
}

func part(lines []string, goal string) (res string) {
	eqs := parse(lines)
	solved, err := SolveAll(eqs)
	VPf("solved = %v, err = %v\n", solved, err)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		if p, ok := solved.Forced[goal]; ok {
			res = fmt.Sprintf("%d_%d", p.(PVal).x, p.(PVal).y)
		} else {
			fmt.Sprintf("Error: %s still free\n", goal)
		}
	}
	return
}		

//////////// Common Parts code

func parse(lines []string) (eqs []Equation) {
	reat := regexp.MustCompile("^([A-Z]+) is at ([-+]?[0-9]+),([-+]?[0-9]+)$")
	refr := regexp.MustCompile("^([A-Z]+) is ([-+]?[0-9]+),([-+]?[0-9]+) from ([A-Z]+)$")
	rebw := regexp.MustCompile("^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$")
	var m []string
	for _, line := range lines {
		var eq Equation
		if m = reat.FindStringSubmatch(line); m != nil {
			// X is at P → 1x = p
			eq = Equation{map[string]int{m[1]: 1},
				PVal{Point{atoi(m[2]), atoi(m[3])}}}
		} else if m = refr.FindStringSubmatch(line); m != nil {
			// X is P from Y → 1x -1y = p
			eq = Equation{map[string]int{m[1]: 1, m[4]: -1},
				PVal{Point{atoi(m[2]), atoi(m[3])}}}
		} else if m = rebw.FindStringSubmatch(line); m != nil {
			// Z isb X and Y → 1x +1y -2z = 0
			eq = Equation{map[string]int{m[2]: 1, m[3]: 1, m[1]: -2}, PVal{Point0}}
		} else {
			panic("Syntax error: " + line)
		}
		eqs = append(eqs, eq)
	}
	return
}

//////////// PrettyPrinting & Debugging functions. See also the VPx functions.
