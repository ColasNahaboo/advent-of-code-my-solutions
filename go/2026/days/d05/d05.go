// Adventofcode 2026, d05, in go. https://adventofcode.com/2026/day/05
// Arguments: -1: use solve part 1 of the problem, default is the second one
// the input file name: default: input,RESULT1,RESULT2.test
// TEST: -1 example 4268
// TEST: example 35332647
// And any file named input-DESCRIPTION,RESULT1,RESULT2.test containing an input

// Input properties:
// - on buttons vlaues of A and B are always single digits

package main

import (
	"fmt"
	"regexp"
	// "flag"
	"slices"
)

type Value []int				// array of digits, MSB: 12 ⇒ []int{1, 2}
type Button struct {
	op   rune 					// 	'=' '*'  '/' '>'  'o' 'b' and ' ' = no-op
	x, y int					// A and B parameters
	s string					// label on the button
}
var noop = Button{' ', 0, 0, "nop"}

// Implementation:

//////////// Options parsing & exec parts

func main() {
	ExecOptions(2, NoXtraOpts, part1, part2)
}

//////////// Part 1

func part1(lines []string) (res int) {
	buttons := parse(lines)
	actions := append(buttons, noop)
	values := make(map[int]int)
	for _, a := range actions {
		for _, b := range actions {
			for _, c := range actions {
				val := Value{0}
				val.Press(a)
				val.Press(b)
				val.Press(c)
				VPf("  %d: [%s][%s][%s]\n", val.Get(), a.s, b.s, c.s)
				values[val.Get()]++
			}
		}
	}
	for v := range values {
		res += v
	}
	return
}

//////////// Part 2

func part2(lines []string) (res int) {
	buttons := parse(lines)
	seen :=  make(map[int]bool)	//  cache
	values := []int{0}		// values to test
	for len(values) > 0 {
		newvalues := []int{}
		for _, v := range values {
			for _, b := range buttons {
				val := MakeValue(v)
				val.Press(b)
				if len(val) <= 4 {
					nv := val.Get()
					if _, ok := seen[nv]; ! ok { // new value
						newvalues = append(newvalues, nv)
						seen[nv] = true
					}
				}
			}
		}
		values = newvalues		// next pass on new values
	}
	for v := range seen {
		res += v
	}
	return
}

//////////// Common Parts code

func parse(lines []string) (res []Button) {
	rebutton := regexp.MustCompile("[[]([->*/octbksp[:digit:]]+)[]]")
	for _, line := range lines {
		bs := rebutton.FindAllStringSubmatch(line, -1)
		for _, b := range bs {
			res = append(res, MakeButton(b[1]))
		}
	}
	return
}

func MakeButton(s string) (b Button) {
	rerepl := regexp.MustCompile("([[:digit:]]+)->([[:digit:]]+)")
	if s[0] == '*' || s[0] == '/' {
		b = Button{rune(s[0]), atoi(s[1:]), 0, s}
	} else if s[0] == 'o' || s[0] == 'b' {
		b = Button{rune(s[0]), 0, 0, s}
	} else if ns := rerepl.FindStringSubmatch(s); ns != nil {
		b = Button{'>', atoi(ns[1]), atoi(ns[2]), s}
	} else {
		b = Button{'=', atoi(s), 0,s }
	}
	return
}

func (val *Value) IsZero() bool {
	return len(*val) == 1 && (*val)[0] == 0
}

func (val *Value) Get() (v int) {
	for _, d := range *val {
		v = v*10 + d
	}
	return
}

func (val *Value) Set(v int) {
	if v == 0 {
		*val = Value{0}
		return
	}
	*val = Value{}
	for i := v; i > 0; i /= 10 {
		*val = append(*val, i%10)
	}
	slices.Reverse(*val)
}

func MakeValue(n int) Value {
	v := Value{}
	v.Set(n)
	return v
}
					
func (val *Value) SetOctal(v int) {
	if v == 0 {
		*val = Value{0}
		return
	}
	*val = Value{}
	for i := v; i > 0; i /= 8 {
		*val = append(*val, i%8)
	}
	slices.Reverse(*val)
}

func (val *Value) Press(b Button) {
	if b.op == '=' {
		*val = append(*val, b.x) // x is always a single digit
	} else if b.op == '*' {
		val.Set(val.Get() * b.x)
	} else if b.op == '/' {
		val.Set(val.Get() / b.x)
	} else if  b.op == '>' {
		if val.IsZero() {
			val.Set(b.y)
		} else {
			for i, v := range *val {
				if v == b.x {
					(*val)[i] = b.y
				}
			}
		}
	} else if b.op == 'o' {
		val.SetOctal(val.Get())
	} else if b.op == 'b' {
		if ! val.IsZero() {
			if len(*val) == 1 {
				(*val)[0] = 0
			} else {
				*val = (*val)[:len(*val)-1]
			}
		}
	} else if b.op == ' ' {		// no=op
	} else {
		panic(fmt.Sprintf("Unknown op: %c", b.op))
	}
}

//////////// PrettyPrinting & Debugging functions. See also the VPx functions.

func DEBUG() {
	if !debug {
		return
	}
	fmt.Println("DEBUG!")
	// ad hoc debug code here
}
