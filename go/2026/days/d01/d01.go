// Adventofcode 2026, d01, in go. https://adventofcode.com/2026/day/01
// Arguments: -1: use solve part 1 of the problem, default is the second one
// the input file name: default: input,RESULT1,RESULT2.test
// TEST: -1 example 186276
// TEST: example 193050
// And any file named input-DESCRIPTION,RESULT1,RESULT2.test containing an input

// Input properties:

// input is lines of numbers
// no tie straddles the 3rd/4th rank (guaranteed by AoC uniqueness)

package main

import (
	"fmt"
	"sort"
	// "flag"
	// "slices"
)

// Implementation:

type NID struct {
	id int
	n int
}

//////////// Options parsing & exec parts

func main() {
	ExecOptions(2, NoXtraOpts, part1, part2)
}

//////////// Part 1

func part1(lines []string) int {
	nid := []NID{}
	for id, n := range parse(lines) {
		nid = append(nid, NID{id, n})
	}
	if len(nid) < 3 {
		panic(fmt.Sprintf("Only %d IDs!", len(nid)))
	}
	sort.Slice(nid, func(i, j int) bool {
		return nid[i].n > nid[j].n
    })
	VPf("%d, %d, %d\n", nid[0].id, nid[1].id, nid[2].id)
	return nid[0].id * nid[1].id * nid[2].id
}

//////////// Part 2

func part2(lines []string) int {
	nid := []NID{}
	for id, n := range parse(lines) {
		nid = append(nid, NID{id, n})
	}
	if len(nid) < 3 {
		panic(fmt.Sprintf("Only %d IDs!", len(nid)))
	}
	sort.Slice(nid, func(i, j int) bool {
		return nid[i].n < nid[j].n
    })
	VPf("%d, %d, %d\n", nid[0].id, nid[1].id, nid[2].id)
	return nid[0].id * nid[1].id * nid[2].id
}

//////////// Common Parts code

func parse(lines []string) map[int]int {
	mid := make(map[int]int)
	for _, line := range lines {
		id := atoi(line)
		mid[id]++
	}
	return mid
}

//////////// PrettyPrinting & Debugging functions. See also the VPx functions.

func DEBUG() {
	if ! debug { return }
	fmt.Println("DEBUG!")
	// ad hoc debug code here
}
