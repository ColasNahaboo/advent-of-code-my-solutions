//go:build ignore
// This is an old version of d07, using indirections via IDs instead of
// directly pointer types, for easier debugging, the objects being then
// readable by humans

// Adventofcode 2026, d07, in go. https://adventofcode.com/2026/day/07
// Arguments: -1: use solve part 1 of the problem, default is the second one
// the input file name: default: input,RESULT1,RESULT2.test
// TEST: -1 example
// TEST: example
// And any file named input-DESCRIPTION,RESULT1,RESULT2.test containing an input

// Input properties:

package main

import (
	"fmt"
	"regexp"
	// "flag"
	// "slices"
)

// Implementation:

type LID string					// location ID is its name
type Loc struct {
	name LID
	set bool					// has its value (p) been computed?
	p Point
	rules []RID					// rules
}
var locs = make(map[LID](*Loc))			// all locations
type RID int					// rule ID
type Rule struct {
	id RID
	op OP
	loc LID
	p Point
	l1, l2 LID
}
var rules = make(map[RID](*Rule))		// all rules

type OP int
var	RAT = OP(0)					// is at
var RFR = OP(1)					// is from
var	RBW = OP(2)					// is between
var RMT = OP(3)					// is mirror of Y through Z

//////////// Options parsing & exec parts

func main() {
	ExecOptionsString(2, NoXtraOpts, part1, part2)
}

//////////// Part 1

func part1(lines []string) (res string) {
	parse(lines)
	shovel := locs[LID("SHOVEL")]
	todo := [](*Rule){}
	for _, r := range rules {
		todo = append(todo, r)
	}
	for {
		VPf("Evaluating %d rules\n", len(todo))
		todo = RulesTodo(todo)
		if shovel.set {
			return itoa(shovel.p.x) + "," + itoa(shovel.p.y)
		}
	}
}

func RulesTodo(todo [](*Rule)) (remains [](*Rule)) {
	for _, r := range todo {
		if ! locs[r.loc].set {
			if locs[r.l1].set && (r.l2 == LID("") || locs[r.l2].set) {
				VPf("  Evaluating rule %v\n", r)
				r.Eval()
				VPf("  ==> %v\n", r.loc)
			} else {
				VPf("  rule inactive %v\n", r)
				remains = append(remains, r)
			}
		}
	}
	return
}

func (r *Rule) Eval() {
	if r.op == RFR {
		locs[r.loc].p = r.p.Add(locs[r.l1].p)
	} else if r.op == RBW {
		locs[r.loc].p = locs[r.l1].p.Add(locs[r.l2].p).Div(2)
	} else if r.op == RMT {
		locs[r.loc].p = locs[r.l2].p.Add(locs[r.l2].p).Delta(locs[r.l1].p)
	} else {
		panic("Cannot eval op " + itoa(int(r.op)))
	}
	locs[r.loc].set = true
}

//////////// Part 2

func part2(lines []string) (res string) {
	parse(lines)
	goal := locs[LID("RHO")]
	todo := [](*Rule){}
	for _, r := range rules {
		todo = append(todo, r)
	}
	for {
		VPf("Evaluating %d rules\n", len(todo))
		todo = RulesTodo(todo)
		if goal.set {
			return itoa(goal.p.x) + "," + itoa(goal.p.y)
		}
	}
	return 
}

//////////// Common Parts code

func parse(lines []string) {
	reat := regexp.MustCompile("^([A-Z]+) is at ([-+]?[0-9]+),([-+]?[0-9]+)$")
	refr := regexp.MustCompile("^([A-Z]+) is ([-+]?[0-9]+),([-+]?[0-9]+) from ([A-Z]+)$")
	rebw := regexp.MustCompile("^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$")
	var m []string
	for _, line := range lines {
		if m = reat.FindStringSubmatch(line); m != nil {
			MakeRule(RAT, m[1], atoi(m[2]), atoi(m[3]))
		} else if m = refr.FindStringSubmatch(line); m != nil {
			MakeRule(RFR, m[1], atoi(m[2]), atoi(m[3]), m[4])
		} else if m = rebw.FindStringSubmatch(line); m != nil {
			MakeRule(RBW, m[1], 0, 0, m[2], m[3])
		} else {
			panic("Syntax error: " + line)
		}
	}
	for _, r := range rules {
		loc := locs[r.loc]
		loc.rules = append(loc.rules, r.id)
	}
}

// Rules can act both ways
func MakeRule(op OP, name string, x, y int, params ...string) {
	MakeLoc(name)
	p := Point{x, y}
	if op == RAT {				// RAT is a pseudo rule, apply it immediately
		l := locs[LID(name)]
		l.set = true
		l.p = p
		VPf("  %v\n", l)
		return
	}
	rule := Rule{op: op, loc: LID(name), p: p}
	if op == RFR {
		MakeLoc(params[0])
		rule.l1 = LID(params[0])
		// Y is p from X ==> Y is -p from X
		rule1 :=  Rule{op: op, loc:  LID(params[0]), p: Point{-x, -y}, l1: LID(name)}
		rid1 := RID(len(rules)+1)
		rules[rid1] = &rule1
	} else if op == RBW {		// X--Z--Y
		MakeLoc(params[0])
		rule.l1 = LID(params[0])
		MakeLoc(params[1])
		rule.l2 = LID(params[1])
		// Z ibw X and Y ==> X mirrors Y through Z
		rule1 :=  Rule{op: RMT, loc: LID(params[0]), p: Point{-x, -y}, l1: LID(params[1]), l2: LID(name)}
		rid1 := RID(len(rules)+1)
		rule1.id = rid1
		rules[rid1] = &rule1
		// Z ibw X and Y ==> Y mirrors X through Z
		rule2:=  Rule{op: RMT, loc: LID(params[1]), p: Point{-x, -y}, l1: LID(params[0]), l2: LID(name)}
		rid2 := RID(len(rules)+1)
		rule2.id = rid2
		rules[rid2] = &rule2
	}
	rid := RID(len(rules)+1)
	rule.id = rid
	rules[rid] = &rule
}

func MakeLoc(name string) {
	if _, ok := locs[LID(name)]; !ok {
		newloc := Loc{LID(name), false, Point{0,0}, []RID{}}
		locs[LID(name)] = &newloc
	}
}

func (l *Loc) Eval() {
	if l.set {
		return
	}
	l.set = true
	// TODO
}

//////////// PrettyPrinting & Debugging functions. See also the VPx functions.

func DEBUG() {
	if ! debug { return }
	fmt.Println("DEBUG!")
	// ad hoc debug code here
}

func VPloc(l *Loc) {
	if ! verbose { return }
	if l.set {
		fmt.Printf("%s={%d,%d}:\n", string(l.name), l.p.x, l.p.y)
	} else {
		fmt.Printf("%s:\n", string(l.name))
	}
	for _, rid :=range l.rules {
		fmt.Printf("  [%d] %v\n", int(rid), *(rules[rid]))
	}
}

func (l Loc) String() string {
	if l.set {
		return fmt.Sprintf("%s={%d,%d}", string(l.name), l.p.x, l.p.y)
	} else {
		return fmt.Sprintf("%s", string(l.name))
	}
}
func (lid LID) String() string {
	if len(string(lid)) > 0 {
		return locs[lid].String()
	} else {
		return "(none)"
	}
}

var opnames = []string{"RAT", "RFR", "RBW", "RMT"}
func (op OP) String() string {
	return opnames[int(op)]
}

func (p Point) String() string {
	return fmt.Sprintf("%d,%d", p.x, p.y)
}

func (r *Rule) String() string {
	s := fmt.Sprintf("[%s(%d) %s is ", r.op.String(), int(r.id), r.loc.String())
	if r.op == RAT {
		s += fmt.Sprintf("at %v", r.p)
	} else if r.op == RFR {
		s += fmt.Sprintf("%v from %v", r.p, r.l1)
	} else if r.op == RBW {
		s += fmt.Sprintf("between %v and %v", r.l1, r.l2)
	} else if r.op == RMT {
		s += fmt.Sprintf("mirror of %v through %v", r.l1, r.l2)
	} else {
		panic("Bad rule op " + itoa(int(r.op)))
	}
	return s
}
