// Adventofcode 2026, d06, in go. https://adventofcode.com/2026/day/06
// Arguments: -1: use solve part 1 of the problem, default is the second one
// the input file name: default: input,RESULT1,RESULT2.test
// TEST: -1 example15 113
// TEST: -1 example31 481
// TEST: -1 example41 841
// TEST: -1 example5r 13
// TEST: -1 example5s 13
// TEST: -1 example5 13
// TEST: -1 example7 25
// TEST: -1 example9 41
// TEST: -1 example 6
// And any file named input-DESCRIPTION,RESULT1,RESULT2.test containing an input

// Input properties:
// List of IDs: tr -c '0-9' '\n' <input,*.test |sort -n|uniq
// pipe by `wc -l` for the number of lights:
// The grid is square. In my input, 1681 IDs, so a grid of 41x41
// Warning: IDs are not consecutive ("2026" is alone)
// The grid is full, there are no holes

package main

import (
	"fmt"
	"regexp"
	// "flag"
	// "slices"
)

// Implementation:

type LID int					// Lights IDs, their label
type Light struct {				// the Light itself, with its connections
	id LID
	mask bool					// is it masked?
	x, y int					// coords for part 2
	cl [](*Light)				// connected ligths
}
var lids = map[LID](*Light){}		// registry of all lights

//////////// Options parsing & exec parts

func main() {
	ExecOptionsString(2, NoXtraOpts, part1, part2)
}

//////////// Part 1

func part1(lines []string) string {
	parse(lines)
	var corner *Light
	//  find a corner, a light with 2 connections ("2-conns")
	for _, l := range lids {
		if len(l.cl) == 2 {
			corner = l
			break
		}
	}
	size := len(corner.Side(corner.cl[0]))
	subsize := size
	VPf("  grid size = %d\n", size + 1)
	for i := 0; i < size/2 ; i++ {
		VPlight("  corner", corner)
		dirs := corner.UnmaskedConnsList()
		// follow the sides until another corner: straight line of 3-conns
		side0 := corner.Side(dirs[0])
		side1 := corner.Side(dirs[1])
		// mask them
		corner.mask = true
		MaskSide(side0)
		MaskSide(side1)
		corner = side0[0].UnmaskedConn()
		subsize--
	}
	return itoa(int(corner.id))
}

// follow sides from a corner: a line of all 3-conns nodes, excluding both ends
func (corner *Light) Side(from *Light) (side [](*Light)) {
	p := corner					// previous light, avoid U-turns
	l := from					// starting light
SIDE:
	for {
		side = append(side, l)
		if l.UnmaskedConns() == 2 {
			return
		}
		for _, sl := range l.cl {
			if sl == p {
				continue
			}
			if uc := sl.UnmaskedConns(); uc == 2 { // other side reached 
				side = append(side, sl)
				return
			} else if uc == 3 { // still on side
				p = l
				l = sl
				continue SIDE
			}
		}
		return					// no n-conns node found, stop
	}
}

func (l0 *Light) UnmaskedConns() (n int) {
	for _, l := range l0.cl {
		if ! l.mask {
			n++
		}
	}
	return
}

func (l0 *Light) UnmaskedConnsList() (ucl [](*Light)) {
	for _, l := range l0.cl {
		if ! l.mask {
			ucl = append(ucl, l)
		}
	}
	return
}

func (l0 *Light) UnmaskedConn() (*Light) {
	for _, l := range l0.cl {
		if ! l.mask {
			return l
		}
	}
	panic(fmt.Sprintf("%d has no connections", l0.id))
}

func MaskSide(ll [](*Light)) {
	for _, l := range ll {
		if l.mask {
			panic(fmt.Sprintf("already masked %d", l.id))
		}
		l.mask = true
	}
}

//////////// Part 2

func part2(lines []string) string {
	parse(lines)
	corners, size := Corners()
	VPf("grid size = %d\n", size)
	for _, corner := range corners {
		var r, c *Light
		for i := range corner.cl {
			ResetPlaces()
			r = corner.cl[i]
			c = corner.cl[(i+1)%2]
			corner.PlaceRC(r, c, 0)
			VPgrid("", size)
			if res := Aligns(Point{47,30}, Point{29,59}, Point{56,35}); len(res) != 0 {
				return res
			}
		}
	}
	return ""
}

func ResetPlaces() {
	for _, l := range lids {
		l.x = 0
		l.y = 0
		l.mask = false
	}
}

func (corner *Light) PlaceRC(r0, c0 *Light, offset int) {
	for {
		VPf("Placing corner %d, row %d col %d\n", corner.id, r0.id, c0.id)
		row := corner.Side(r0)
		VPside("row", row)
		for i, r := range row {
			r.Place(i + offset + 1, offset)
		}
		col := corner.Side(c0)
		VPside("col", col)
		for i, c := range col {
			c.Place(offset, i + offset + 1)
		}
		// next inside corner
		corner.mask = true
		MaskSide(row)
		MaskSide(col)
		offset++
		corner = row[0].UnmaskedConn()
		corner.Place(offset, offset)
		if len(corner.cl) == 2 { // reached the other corner
			break
		}
		r0 = row[1].UnmaskedConn()
		c0 = col[1].UnmaskedConn()
	}
}

func (l *Light) Place(x, y int) {
	VPf("    %d[%d,%d]\n", l.id, x, y)
	l.x = x
	l.y = y
}

func Corners() (cl [](*Light), size int) {
	for _, l := range lids {
		if len(l.cl) == 2 {
			cl = append(cl, l)
		}
	}
	size = len(cl[0].Side(cl[0].cl[0])) + 1
	return
}

func Aligns(p1, p2, p3 Point) string {
	d1 := p1.Delta(p2)
	d2 := p2.Delta(p3)
	l1 := Point{lids[LID(1)].x, lids[LID(1)].y}
	l2 := Point{lids[LID(2)].x, lids[LID(2)].y}
	l3 := Point{lids[LID(3)].x, lids[LID(3)].y}
	if l1.Delta(l2).Equal(d1) && l2.Delta(l3).Equal(d2) {
		offset := l1.Delta(p1)
		x2026 := lids[LID(2026)].x + offset.x
		y2026 := lids[LID(2026)].y + offset.y
		return fmt.Sprintf("%d,%d", x2026, y2026)
	}
	return ""
}

//////////// Common Parts code

func parse(lines []string) (res []string) {
	renum := regexp.MustCompile("[[:digit:]]+") // example code body, replace.
	for _, line := range lines {
		ns := atoil(renum.FindAllString(line, -1))
		if len(ns) == 0 {
			continue
		}
		l0 := LightOf(ns[0])
		for i := 1; i < len(ns); i++ {
			l := LightOf(ns[i])
			l0.Connect(l)
		}
	}

	conns := [5]int{}
	for _, l := range lids {
		conns[int(len(l.cl))]++
	}
	VPf("n-connections: %v\n", conns)

	return
}

func LIDof(n int) LID {
	return LightOf(n).id
}

func LightOf(label int) *Light {
	pl, ok := lids[LID(label)]
	if ! ok {
		l := Light{LID(label), false, 0, 0, [](*Light){}}
		pl = &l
		lids[LID(label)] = pl
	}
	return pl
}

func (l1 *Light) Connect(l2 *Light) {
	l1.ConnectTo(l2)
	l2.ConnectTo(l1)
}

func (l1 *Light) ConnectTo(l2 *Light) {
	for _, lic := range l1.cl {
		if lic.id == l2.id {
			return
		}
	}
	l1.cl = append(l1.cl, l2)
}

//////////// General BFS



//////////// PrettyPrinting & Debugging functions. See also the VPx functions.

func DEBUG() {
	if ! debug { return }
	fmt.Println("DEBUG!")
	// ad hoc debug code here
}

func VPside(label string, ls [](*Light)) {
	if ! verbose { return }
	fmt.Printf("  %s:", label)
	for _, l := range ls {
		fmt.Printf(" %d", int(l.id))
	}
	fmt.Printf("\n")
}

func VPlight(label string, l *Light) {
	if ! verbose { return }
	mask := ""
	if l.mask {
		mask="m"
	}
	fmt.Printf("  %s: [%d]%s", label, l.id, mask)
	for _, sl := range l.cl {
		fmt.Printf(" %d", sl.id)
	}
	fmt.Printf("\n")
}

func VPgrid(label string, size int) {
	if ! verbose { return }
	b := MakeBoard[int](size, size)
	for id, l := range lids {
		b.Set(Point{l.x, l.y}, int(id))
	}
	fmt.Printf("Board %dx%d %s\n", b.w, b.h, label)
	for y := range b.h {
		for x  := range b.w {
			var pad string
			if int( b.a[x][y]) < 10 {
				pad = " "
			} else {
				pad = ""
			}
			fmt.Printf(" %s%d", pad, b.a[x][y])
		}
		fmt.Print("\n")
	}
}
