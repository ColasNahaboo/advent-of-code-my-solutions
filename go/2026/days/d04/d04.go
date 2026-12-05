// Adventofcode 2026, d04, in go. https://adventofcode.com/2026/day/04
// Arguments: -1: use solve part 1 of the problem, default is the second one
// the input file name: default: input,RESULT1,RESULT2.test
// TEST: -1 example 16
// TEST: example2 16
// TEST: -1 example-1 3
// TEST: -1 example-2 2
// TEST: -1 example-3 5
// TEST: -1 example-4 4
// TEST: -1 example-5 1
// TEST: -1 example-6 1
// And any file named input-DESCRIPTION,RESULT1,RESULT2.test containing an input

// Input properties:

package main

import (
	"fmt"
	"strings"
	// "flag"
	// "slices"
)

// Implementation:

type Instr int
type Prog []Instr
type Bar int
type BarCode []Bar				// color index or -1 for `?`

//////////// Options parsing & exec parts

func main() {
	ExecOptions(2, NoXtraOpts, part1, part2)
}

//////////// Part 1

func part1(lines []string) (res int) {
	for _, bc := range parse(lines) {
		plen := bc.minProgLen()
		VPf("  %d \"%s\"\n", plen, bc.s())
		res += plen
	}
	return 
}

//////////// Part 2

func part2(lines []string) (res int) {
	bc := BarCode{}
	for _, lbc := range parse(lines) {
		bc = append(bc, lbc...)
	}
	return bc.minProgLen()
}

//////////// Common Parts code

func parse(lines []string) (res []BarCode) {
	for _, line := range lines {
		res = append(res, MakeBarCode(line))
	}
	return
}

func (bc BarCode) minProgLen() (plen int) {
	plen = bc.uniqueBars()
	if plen == 0 {				// especial case, bc is only ?
		return 1
	}
PROGLEN:
	for ; plen <= len(bc); plen++ {
		for pi := 0; pi < plen; pi++ {  // examine instruction positions in it
			i := Instr(-1)				// initially, can take any value
			for pb := pi; pb < len(bc); pb += plen {
				if bc[pb] == Bar(-1) || (int(i) >= 0 && Bar(i) == bc[pb]) {
					continue	// it fits
				}
				if i == Instr(-1) { // then i must be the specified bar
					i = Instr(bc[pb])
				} else {		// mismatch! this plen is impossible! next one.
					continue PROGLEN
				}
			}
		}
		return
	}
	return 0					// fail, should never happen
}
	
//////////// Barcode/Prog Index <-> Color names conversions 

const barString = "roygbv"
var barList = MakeBarCode(barString)

func MakeBarCode(s string) (barcode BarCode) {
	barcode = BarCode{}
	for _, b := range s {
		barcode = append(barcode, byte2Bar(byte(b)))
	}
	return
}
func byte2Bar(color byte) (bar Bar) {
	return Bar(strings.IndexByte(barString, color))
}
func (b Bar)byte() byte {
	if b >= 0 {
		return barString[int(b)]
	}
	return byte('?')
}
func (b Bar)s() string {
	return string(b.byte())
}
func (barcode BarCode)s() (s string) {
	ba := []byte{}
	for _, b := range barcode {
		ba = append(ba, b.byte())
	}
	return string(ba)
}
func (barcode BarCode)uniqueBars() (n int) {
	occurs := make(map[Bar]int)
	for _, b := range barcode {
		if int(b) >= 0 {
			occurs[b]++
		}
	}
	return len(occurs)
}
	

func MakeProg(s string) (prog Prog) {
	prog = Prog{}
	for _, b := range s {
		prog = append(prog, byte2Instr(byte(b)))
	}
	return
}
func byte2Instr(color byte) (instr Instr) {
	return Instr(strings.IndexByte(barString, color))
}
func (b Instr)byte() byte {
	if b >= 0 {
		return barString[int(b)]
	}
	return byte('?')
}
func (i Instr)s() string {
	return string(i.byte())
}
func (prog Prog)s() (s string) {
	ba := []byte{}
	for _, b := range prog {
		ba = append(ba, b.byte())
	}
	return string(ba)
}

	
//////////// PrettyPrinting & Debugging functions. See also the VPx functions.

func DEBUG() {
	if ! debug { return }
	fmt.Println("DEBUG!")
	// ad hoc debug code here
}
