// Adventofcode 2018, d15, in go. https://adventofcode.com/2018/day/15
// Arguments: -1: use solve part 1 of the problem, default is the second one
// the input file name: default: input,RESULT1,RESULT2.test
// TEST: -1 example 27730
// TEST: -1 example1 36334
// TEST: -1 example2 39514
// TEST: -1 example3 27755
// TEST: -1 example4 28944
// TEST: -1 example5 18740
// TEST: example
// And any file named input-DESCRIPTION,RESULT1,RESULT2.test containing an input

/* input analysis: 32x32 grid, 20 Gnomes, 10 Elves. 
Pseudocode for part1:
- loop round:
  - loop units:
  - unit has no targets ==> end rounds
  - unit adj to a target ==> attack
  - unit get list of smallests adjacent-to-target paths
  - no paths to any adj ==> continue units
  - choose path(s) to adj square at the least reading-order
  - move one step on a path, with 1st square with the least reading-order
  - once on adj, choose the target with least hp (tied: reading order)
    ==> attack
  - attack:
    - removes attacker AP to target HP
    - if target HP <= 0 ==> dies: get removed
- end: nrounds * sum of all HPs
*/

package main

import (
	"fmt"
	"cmp"
	// "flag"
	"slices"
)

const (
	// board cells are ints, bitsets of:
	WALL = 1
	ELF = 2
	GOB = 4
	WALLMASK = WALL | ELF | GOB
	EADJN = 8					// there is an Elf adjacent to the N
	EADJW = 16					// there is an Elf adjacent to the W
	EADJE = 32					// there is an Elf adjacent to the E
	EADJS = 64					// there is an Elf adjacent to the S
	EADJMASK = EADJN | EADJW | EADJE | EADJS
	GADJN = 128					// there is an Elf adjacent to the N
	GADJW = 256					// there is an Elf adjacent to the W
	GADJE = 512					// there is an Elf adjacent to the E
	GADJS = 1024				// there is an Elf adjacent to the S
	GADJMASK = GADJN | GADJW | GADJE | GADJS
	// indexes to races
	DEADRACE = -1
	ELFRACE = 0
	GOBRACE = 1
)

type Unit struct {
	race int					// DEADRACE, ELFRACE, GOBRACE. ennemy is ^1
	p Point
	hp, ap int
}

type Race struct {
	name string
	units []Unit
	deads bool					// dirty flag, are there deads to remove?
	adjs []uint					// board cell val bitset of adjacents to
	adjmask uint				// union of all bitsets above
}

// we use global variables to simplify.
// We could also wrap them into a global context, e.g World, Problem ,...
var b Board[uint]
var races = []Race{
	Race{"Elf", []Unit{}, false, []uint{EADJN,EADJW,EADJE,EADJS}, EADJMASK},
	Race{"Gob", []Unit{}, false, []uint{GADJN,GADJW,GADJE,GADJS}, GADJMASK},
}
// we use direction order of NWES that are thus in reading order
var DirsAdj = []int{0, 3, 1, 2} // indexes in DirsOrtho
var DirsAdjBits = []int{8, 4, 2, 1} // bit mult of ELF or GOB to the SEWN
var DirsAdjPoints = []Point{Point{0,-1},Point{-1,0},Point{1,0},Point{0,1}}

//////////// Options parsing & exec parts

func main() {
	ExecOptions(2, NoXtraOpts, part1, part2)
}

//////////// Part 1

func part1(lines []string) (res int) {
	parse(lines)
	rounds := 0
	for Round() {
		rounds++
	}
	return rounds * UnitsHP()
}

func Round() (ended bool) {
	for {
		u := NextAliveUnit()
		enr := race[u.race ^ 1]		// ENemies Race
		if len(enr.units) == 0 {	// end of war
			return true
		}
		if cell := b.a[u.p.x][u.p.y]; cell & adjmask { // already adj to some?
			if en := ClosestHPRO(u, enr); en.ap > 0 {
				Attack(u, en)
				continue
			}
		}
		allpaths := SmallestPathsToAny(u, enr)
		if len(allpaths == 0) { continue }
		paths := SmallestRODests(allpaths)
		step := SmallestROStep(paths)
		MoveTo(u, step)
		tadjs := TargetsAdjTo(u)
		if len(tadjs) == 0 { continue }
		SortHPRO(tadjs)
		Attack(adjs[0])
	}
}
		
// clean deads if any, and return the first unit for RO
func NextAliveUnit() (nextu Unit) {
	minro := maxint
	for i := range 2 {
		if races[i].deads {
			units := []Unit{}
			for _, u := range races[i].units {
				if u.race != DEADRACE {
					units = append(units, u)
				}
			}
			races[i].units = units
		}
		for _, u := range races[i].units {
			if ro := RO(u); ro < minro {
				minro = ro
				nextu = u
			}
		}
	}
	return
}

// find the enemy with least HP, RO to choose between equals
// non found? return a null one (with its ap == 0)
func ClosestHPRO(u Unit, enr Race) (adj Unit) {
	hp := maxint
	cell := b.a[u.p.x][u.p.y]
	for i := 0; i< 4; i++ {
		if (cell & enr.adjs[i]) != 0 {
			en := UnitAt(enr.units, u.p.StepOrtho(DirsAdj[i]))
			if en.hp < hp {
				hp = en.hp
				adj = en
			}
		}
	}
	return
}
				
func UnitAt(us []Unit, p Point) Unit {
	for _, u := range us {
		if u.p == p && u.race != DEADRACE {
			return u
		}
	}
	panic(fmt.Printf("No target found at %v for %v", p, us))
}

func RO(u Unit) int {			// reading order
	return u.p.x + b.w * u.p.y
}

// the list of all the smallest paths to any cell adjacent to an enemy
func SmallestPathsToAny(p Point, enr Race) (paths [][]Point) {
	if (b.a[p.x][p.y] & enr.adjmask) |= 0 { // reached adj to enemy
		return &PointChain{p: p}
	}
}




//////////// Part 2

func part2(lines []string) (res int) {
	parse(lines)
	return 
}

//////////// Common Parts code

func parse(lines []string) () {
	b := MakeBoard[uint](len(lines[0]), len(lines))
	gs := []Unit{}
	es := []Unit{}
	for y, line := range lines {
		for x, r := range line {
			if r == '#' {
				b.a[x][y] |= WALL
			} else if r == 'E' {
				p := Point{x, y}
				u := Unit{race:ELF, p:p, hp:200, ap:3}
				b.a[x][y] |= ELF
				MarkAdj(p, ELF)
				es = append(es, u)
			} else if r == 'G' {
				p := Point{x, y}
				u := Unit{race:GOB, p:p, hp:200, ap:3}
				b.a[x][y] |= GOB
				MarkAdj(p, GOB)
				es = append(es, u)
			}
		}
	}
	return &b, units
}

// mark all the points adjacents, to point to it: EADJS for the one to the N
func MarkAdj(p Point, side uint) {
	for d, bit := range DirsAdjBits {
		b[p.x + DirsAdjPoints[d].x][p.y + DirsAdjPoint[d].y] |= side * bit
	}
}

func UnMarkAdj(p Point, side uint) {
	for d, bit := range DirsAdjBits {
		b[p.x + DirsAdjPoints[d].x][p.y + DirsAdjPoint[d].y] &= ^(side * bit)
	}
}

//////////// PrettyPrinting & Debugging functions. See also the VPx functions.

func DEBUG() {
	if ! debug { return }
	fmt.Println("DEBUG!")
	// ad hoc debug code here
}
