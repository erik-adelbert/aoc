// aoc7.go --
// advent of code 2026 day 7
//
// https://adventofcode.com/2026/day/7
// https://github.com/erik-adelbert/aoc
//
// (ɔ) Erik Adelbert - erik_AT_adelbert_DOT_fr
// -------------------------------------------
// 2026-12-7: initial commit

package main

import (
	"cmp"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)

	shovel, X := solve(in)
	print(shovel, X)
}

func solve(input []byte) (point, point) {
	pts, rules := parse(string(input))

	shovel, X := pointID("SHOVEL"), pointID("X")

	points := make([]int, 0, len(pts))

	nknown := 0
	sid, xid := -1, -1
	for i, p := range pts {
		if p.known {
			nknown++
		}
		switch p.id {
		case shovel:
			sid = i
		case X:
			xid = i
		default:
			points = append(points, i)
		}
	}

	slices.SortFunc(points, func(a, b int) int {
		return cmp.Compare(pts[a].id, pts[b].id)
	})

	points = append(points, sid, xid)

	index := make([]int, len(points))
	for i, original := range points {
		index[original] = i
	}

	basis := make([]*equation, len(points))
	rows := make([]equation, nknown+len(rules))

	next := 0
	for i, original := range points {
		if p := pts[original]; p.known {
			row := &rows[next]
			next++

			row.init(p.x, p.y)
			row.add(i, 1)

			gauss(basis, row)
		}
	}

	for _, r := range rules {
		row := &rows[next]
		next++

		row.init(r.δx, r.δy)

		if r.kind == midConstraint {
			row.add(index[r.points[0]], 2)
			row.add(index[r.points[1]], -1)
			row.add(index[r.points[2]], -1)
		} else {
			row.add(index[r.points[0]], 1)
			row.add(index[r.points[1]], -1)
		}

		gauss(basis, row)
	}

	// target variables are last, so their pivot rows cannot depend on other points
	targets := [2][2]float64{}

	sid, xid = len(points)-2, len(points)-1 // indices of target variables (SHOVEL and X)

	for i := xid; i >= sid; i-- {
		row := basis[i]

		res := &targets[i-sid]
		res[0], res[1] = row.x, row.y

		for _, term := range row.terms {
			if term.index == i {
				continue
			}

			dep := &targets[term.index-sid]

			res[0] -= term.value * dep[0]
			res[1] -= term.value * dep[1]
		}
	}

	return point{x: int(targets[0][0]), y: int(targets[0][1]), known: true},
		point{x: int(targets[1][0]), y: int(targets[1][1]), known: true}
}

type point struct {
	x, y  int
	known bool
}

type node struct {
	id uint32
	point
}

const (
	offConstraint = 'o'
	midConstraint = 'm'
)

type constraint struct {
	kind   byte
	points [3]int
	δx, δy int
}

const datasz = 1024

func parse(input string) ([]node, []constraint) {
	rules := make([]constraint, 0, datasz)
	points := make([]node, 0, datasz)
	indices := make(map[uint32]int, datasz)

	intern := func(name string) int {
		id := pointID(name)

		if i, ok := indices[id]; ok {
			return i
		}

		i := len(points)
		indices[id] = i

		points = append(points, node{id: id})
		return i
	}

	for line := range strings.SplitSeq(input[:len(input)-1], "\n") {
		name, tail, _ := strings.Cut(line, " is ")
		id := intern(name)

		if cs, ok := strings.CutPrefix(tail, "at "); ok {
			x, y := coords(cs)
			points[id].point = point{x: x, y: y, known: true}

			continue
		}

		c := constraint{points: [3]int{id}}

		if tail, ok := strings.CutPrefix(tail, "between "); ok {
			left, right, _ := strings.Cut(tail, " and ")

			c.kind = midConstraint
			c.points[1], c.points[2] = intern(left), intern(right)
		} else {
			cs, src, _ := strings.Cut(tail, " from ")

			x, y := coords(cs)

			c.kind = offConstraint
			c.points[1], c.δx, c.δy = intern(src), x, y
		}

		rules = append(rules, c)
	}

	return points, rules
}

type term struct {
	index int
	value float64
}

type equation struct {
	terms  []term
	inline [4]term
	x, y   float64
}

func (row *equation) init(x, y int) {
	row.x, row.y = float64(x), float64(y)
	row.terms = row.inline[:0]
}

func (row *equation) add(index int, coefficient int64) {
	row.adjust(index, float64(coefficient))
}

func (row *equation) adjust(index int, delta float64) {
	i := 0

	// Insert and delete helpers for the sorted list of terms.
	insert := func(i int, v float64) {
		row.terms = append(row.terms, term{})
		copy(row.terms[i+1:], row.terms[i:])
		row.terms[i] = term{index: index, value: v}
	}

	delete := func(i int) {
		copy(row.terms[i:], row.terms[i+1:])
		row.terms = row.terms[:len(row.terms)-1]
	}

	const ε = 1e-9 // input is nice

	isZero := func(v float64) bool {
		return math.Abs(v) < ε
	}

	for i < len(row.terms) && row.terms[i].index < index {
		i++
	}

	if i < len(row.terms) && row.terms[i].index == index {
		row.terms[i].value += delta
		if isZero(row.terms[i].value) {
			delete(i)
		}

		return
	}

	if isZero(delta) {
		return
	}

	insert(i, delta)
}

func gauss(basis []*equation, row *equation) {
	for len(row.terms) != 0 {
		pivot := row.terms[0].index

		if basis[pivot] == nil {
			fact := row.terms[0].value

			if fact != 1 {
				for i := range row.terms {
					row.terms[i].value /= fact
				}

				row.x /= fact
				row.y /= fact
			}

			basis[pivot] = row
			return
		}

		fact := row.terms[0].value
		other := basis[pivot]

		for _, term := range other.terms {
			row.adjust(term.index, -fact*term.value)
		}

		row.x -= fact * other.x
		row.y -= fact * other.y
	}
}

func pointID(name string) uint32 {
	var id uint32

	// five bits per letter preserve lexical order, with zero padding for short names.
	for i := range name {
		id |= uint32(name[i]-'A'+1) << (25 - 5*i)
	}

	return id
}

func coords(coords string) (int, int) {
	x, y, _ := strings.Cut(coords, ",")
	return atoi(x), atoi(y)
}

func atoi(s string) int {
	sign := 1

	switch s[0] {
	case '-':
		sign = -1
		s = s[1:]
	case '+':
		s = s[1:]
	}

	n := 0
	for i := range s {
		n = n*10 + int(s[i]-'0')
	}

	return sign * n
}

func print(a, b point) {
	var out []byte

	out = strconv.AppendInt(out, int64(a.x), 10)
	out = append(out, ',')
	out = strconv.AppendInt(out, int64(a.y), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b.x), 10)
	out = append(out, ',')
	out = strconv.AppendInt(out, int64(b.y), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
