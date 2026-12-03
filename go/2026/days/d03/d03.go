// Adventofcode 2026, d03, in go. https://adventofcode.com/2026/day/03
// Arguments: -1: use solve part 1 of the problem, default is the second one
// the input file name: default: input,RESULT1,RESULT2.test
// TEST: -1 example1-3 5
// TEST: -1 example1-4 30
// TEST: -1 example1-1-4 1
// TEST: example2-1-1 1
// And any file named input-DESCRIPTION,RESULT1,RESULT2.test containing an input

// Input properties:
// input maps are squares

package main

import (
	"fmt"
)

// Implementation:

//////////// Options parsing & exec parts

func main() {
	ExecOptions(2, NoXtraOpts, part1, part2)
}

//////////// Part 1

var nsquares int
var diag1 = Point{1, 1}

func part1(lines []string) int {
	b := parse(lines)
	b.Apply2D(NSquaresAt)
	return nsquares
}

// try all squares that have upper left corner at p
func NSquaresAt(b *Board[bool], p Point) {
	for q := p.Add(diag1); b.Inside(q); q = q.Add(diag1) {
		if b.Get(p) && b.Get(q) &&
			b.Get(Point{p.x, q.y}) && b.Get(Point{q.x, p.y}) {
			nsquares++
		}
	}
}

//////////// Part 2

func part2(lines []string) (res int) {
	b := parse(lines)
	rsquaresInit(b.w)
	b.Apply2D(NRSquaresAt)
	return nsquares
}

// try all rotated squares that have upper left corner at p
func NRSquaresAt(b *Board[bool], p Point) {
SQUARE:
	for _, square := range rsquares { // all rotations
		for _, dq := range square {	  // check corners
			q := p.Add(dq)
			if ! b.GetOr(q, false) {
				continue SQUARE
			}
		}
		nsquares++
	}
}

var rsquares [][4]Point			// the deltas of the 3 other points

func rsquaresInit(size int) {
	p0 := Point{0, 0}						// top left
	for s := 1; s < size; s++ {				// square size
		for i := 0; i < s; i++ {			// square rotation
			p1 := p0.Add(Point{s - i, i})	// top right
			p2 := p0.Add(Point{s - 2*i, s}) // bottom right
			p3 := p0.Add(Point{-i, s-i})	// bottom left
			rsquares = append(rsquares, [4]Point{p0, p1, p2, p3})
		}
	}
}

//////////// Common Parts code

func parse(lines []string) *Board[bool] {
	return ParseBoard[bool](lines, ParseCellBool)
}

//////////// PrettyPrinting & Debugging functions. See also the VPx functions.

func DEBUG() {
	if ! debug { return }
	fmt.Println("DEBUG!")
	// ad hoc debug code here
}
