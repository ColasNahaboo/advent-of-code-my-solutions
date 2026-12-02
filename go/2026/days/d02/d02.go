// Adventofcode 2026, d02, in go. https://adventofcode.com/2026/day/02
// Arguments: -1: use solve part 1 of the problem, default is the second one
// the input file name: default: input,RESULT1,RESULT2.test
// TEST: -1 example 16
// TEST: -1 example1 11
// TEST: -1 example2 30
// TEST: -1 example3 35
// TEST: example2-1 32
// TEST: example2-2 33
// TEST: example2-3 55
// TEST: example2-4 103
// And any file named input-DESCRIPTION,RESULT1,RESULT2.test containing an input

// Input properties:
// - programs start with r
// - waypoints repeating pattern is always the same

package main

import (
	"fmt"
	// "flag"
	// "slices"
)

// Implementation:

type Color byte					// we are using bytes, not UTF-8 runes
var waypoints []Color
type ColPair [2]Color
var jumpTable map[ColPair]int
type Instrs map[Color]int

var waypointsString = "roygbv"

//////////// Options parsing & exec parts

func main() {
	ExecOptions(2, NoXtraOpts, part1, part2)
}

//////////// Part 1

func part1(lines []string) int {
	prog := parse(lines)
	pos := 0
	for _, i := range prog {
		pos += Jump(i, waypoints[pos % len(waypoints)])
	}
	return pos
}

//////////// Part 2

func part2(lines []string) (res int) {
	prog := parse(lines)
	progi := progInstructions(prog) // how many remaining of each instructions
	pos := 0
	for _, _ = range prog {
		pos += progi.JumpBest(pos, waypoints[pos % len(waypoints)])
	}
	return pos
}

func progInstructions(prog []Color) (progi Instrs) {
	progi = make(Instrs, len(waypoints))
	for _, i := range prog {
		progi[i]++
	}
	return
}

func (progi Instrs) JumpBest(pos int, c Color) (jmp int) {
	var jmpi Color
	for i, n := range progi {
		if n > 0 {
			if Jump(i, c) > jmp {
				jmp = Jump(i, c)
				jmpi = i
			}
		}
	}
	progi[jmpi]--
	return
}

//////////// Common Parts code

func parse(lines []string) (prog []Color) {
	prog = []Color{}
	for i := 0; i < len(lines[0]); i++ {
		prog = append(prog, Color(lines[0][i]))
	}
	MakeJumpTable()
	return
}

func Jump(i, c Color) int {
	return jumpTable[ColPair{i, c}]
}

func MakeJumpTable() {
	for i := 0; i < len("roygbv"); i++ {
		waypoints = append(waypoints, Color(waypointsString[i]))
	}
	var j int
	jumpTable = make(map[ColPair]int)
	for _, i := range waypoints { // all possible instructions
		for pc, c := range waypoints { // all possible waypoints
			for j = pc+1; waypoints[j % len(waypoints)] != i; j++ {
			}
			jumpTable[ColPair{i, c}] = j - pc
		}
	}
}

//////////// PrettyPrinting & Debugging functions. See also the VPx functions.

func DEBUG() {
	if ! debug { return }
	fmt.Println("DEBUG!")
	// ad hoc debug code here
}
