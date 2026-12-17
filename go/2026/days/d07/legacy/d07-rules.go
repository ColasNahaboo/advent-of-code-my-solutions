//go:build ignore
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
	"slices"
)

// Implementation:

type Loc struct {				// Locations
	name string
	set bool					// has its value (p) been computed?
	p Point
}
var locs = make(map[string](*Loc)) // all locations indexed by their name

type Rule struct {
	op OP						// the rule (computation) type
	loc *Loc					// what location (variable) does it comnpute
	p Point						// coords data used by the rule
	l1, l2 *Loc					// optional locations used to compute
}
var rules = [](*Rule){}			// list of all rules
var rulesForLoc = make(map[*Loc][](*Rule)) // rules computing a Loc

type OP string

const (
	RAT OP = "RAT" // is at
	RFR OP = "RFR" // is from
	RBW OP = "RBW" // is between
	RMT OP = "RMT" // is mirror of Y through Z (synth)
	REQ OP = "REQ" // is equal to (synth)
)
var validOps = []OP{RAT, RFR, RBW, RMT, REQ} // for parsing checks

//////////// Options parsing & exec parts

func main() {
	ExecOptionsString(2, NoXtraOpts, part1, part2)
}

//////////// Part 1

func part1(lines []string) (res string) {
	parse(lines)
	shovel := locs["SHOVEL"]
	todo := rules
	var evals int
	for {
		VPf("Evaluating %d rules\n", len(todo))
		todo, evals = RulesTodo(todo)
		if shovel.set {
			return S(shovel)
		}
		if evals == 0 {
			panic("stuck: no rules to eval out of " + itoa(len(rules)))
		}
	}
}

func RulesTodo(todo [](*Rule)) (remains [](*Rule), evals int) {
	for _, r := range todo {
		if ! r.loc.set {
			if r.l1.set && (r.l2 == nil || r.l2.set) {
				VPf("  Evaluating rule %v\n", r)
				r.Eval()
				evals++
				VPf("  ==> %v\n", r.loc)
			} else {
				remains = append(remains, r)
			}
		}
	}
	return
}

func (r *Rule) Eval() {
	if r.op == RFR {
		r.loc.p = r.p.Add(r.l1.p)
	} else if r.op == RBW {
		r.loc.p = r.l1.p.Add(r.l2.p).Div(2)
	} else if r.op == RMT {
		r.loc.p = r.l2.p.Add(r.l2.p).Delta(r.l1.p)
	} else if r.op == REQ {
		r.loc.p = r.l1.p
	} else {
		panic("Cannot eval op " + r.op)
	}
	r.loc.set = true
}

//////////// Part 2

func part2(lines []string) (res string) {
	parse(lines)
	goal := locs["X"]
	todo := rules
	var evals int
	for {
		VPf("Evaluating %d rules\n", len(todo))
		todo, evals = RulesTodo(todo)
		if goal.set {
			return S(goal.p)
		}
		if evals == 0 {
			dumpState()
			return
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
	rulesForLocMake()
}

func rulesForLocMake() {
	for _, r := range rules {
		rulesForLoc[r.loc] = AppendUniqueElt(rulesForLoc[r.loc], r)
    }
}

// Rules can act both ways
func MakeRule(op OP, name string, x, y int, params ...string) {
	if slices.Index(validOps, op) == -1 {
		panic("Invalid op")
	}
	l := MakeLoc(name)
	p := Point{x, y}
	if op == RAT {				// RAT is a pseudo rule, apply it immediately
		l.set = true
		l.p = p
		VPf("  %v\n", l)
		return
	}
	rule := Rule{op: op, loc: l, p: p} // common part to all Rules
	if op == RFR {
		l1 := MakeLoc(params[0])
		rule.l1 = l1
		rules = append(rules, &rule)
		// reverse rule: Y is p from X ==> Y is -p from X
		rule1 :=  Rule{op: op, loc: l1, p: Point{-x, -y}, l1: l}
		rules = append(rules, &rule1)
	} else if op == RBW {		// X--Z--Y
		l1 := MakeLoc(params[0])
		l2 := MakeLoc(params[1])
		rule.l1 = l1
		rule.l2 = l2
		rules = append(rules, &rule)
		// Z ibw X and Y ==> X mirrors Y through Z
		rule1 := Rule{op: RMT, loc: l1, l1: l2, l2: l}
		rules = append(rules, &rule1)
		FactorRBW(&rule1)
		// Z ibw X and Y ==> Y mirrors X through Z
		rule2 := Rule{op: RMT, loc: l2, l1: l1, l2: l}
		rules = append(rules, &rule2)
		FactorRBW(&rule2)
	}
}

func MakeLoc(name string) *Loc {
	if len(name) == 0 {
		panic("MakeLoc or empty string")
	}
	if l, ok := locs[name]; !ok {
		newloc := Loc{name, false, Point{0,0}}
		locs[name] = &newloc
		return &newloc
	} else {
		return l
	}
}

// RBW X1 Y Z and RBW X2 Y Z ==> X2 == X1
var rbws = make(map[[2]*Loc]*Loc)
func FactorRBW(r *Rule) {
	if l, ok := rbws[[2]*Loc{r.l1, r.l2}]; ! ok {
		rbws[[2]*Loc{r.l1, r.l2}] = r.loc
	} else {
		rule1 := Rule{op: REQ, loc: l, l1: r.loc}
		rules = append(rules, &rule1)
		rule2 := Rule{op: REQ, loc: r.loc, l1: l}
		rules = append(rules, &rule2)
	}
}

//////////// PrettyPrinting & Debugging functions. See also the VPx functions.

func DEBUG() {
	if ! debug { return }
	fmt.Println("DEBUG!")
	// ad hoc debug code here
}

func (l *Loc) String() string {
	if l.set {
		return fmt.Sprintf("%s{%d,%d}", string(l.name), l.p.x, l.p.y)
	} else {
		return fmt.Sprintf("%s", string(l.name))
	}
}

func (p Point) String() string {
	return fmt.Sprintf("%d,%d", p.x, p.y)
}

func (r *Rule) String() string {
	s := fmt.Sprintf("[%s: %s is ", r.op, r.loc.String())
	if r.op == RAT {
		s += fmt.Sprintf("at %v", r.p)
	} else if r.op == RFR {
		s += fmt.Sprintf("%v from %v", r.p, r.l1)
	} else if r.op == RBW {
		s += fmt.Sprintf("between %v and %v", r.l1, r.l2)
	} else if r.op == RMT {
		s += fmt.Sprintf("mirror of %v through %v", r.l1, r.l2)
	} else if r.op == REQ {
		s += fmt.Sprintf("equal to %v", r.l1)
	} else {
		panic("Bad rule op " + r.op)
	}
	return s + " ]"
}

func dumpState() {
	for _, r := range rules {
		fmt.Println(r)
	}
}
