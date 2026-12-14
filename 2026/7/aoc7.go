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
	"bytes"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)

	shovel, X := solve(in)
	print(shovel, X)
}

func solve(input []byte) (point, point) {
	pts, rules := parse(input)

	shovel, X := hash([]byte("SHOVEL")), hash([]byte("X"))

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
		return int(pts[a].id - pts[b].id)
	})

	points = append(points, sid, xid)

	index := make([]int, len(points))
	for i, pix := range points {
		index[pix] = i
	}

	basis := make([]*equation, len(points))
	rows := make([]equation, nknown+len(rules))

	nxt := 0
	for i, pix := range points {
		if p := pts[pix]; p.known {
			row := &rows[nxt]
			nxt++

			row.init(p.x, p.y)
			row.add(i, 1)

			gauss(basis, row)
		}
	}

	for _, r := range rules {
		row := &rows[nxt]
		nxt++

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

		// for _, term := range row.terms { // not exercized in the input
		// 	if term.index == i {
		// 		continue
		// 	}

		// 	dep := &targets[term.index-sid]

		// 	res[0] -= term.value * dep[0]
		// 	res[1] -= term.value * dep[1]
		// }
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

func parse(input []byte) ([]node, []constraint) {
	index := make(map[uint32]int, datasz)
	rules := make([]constraint, 0, datasz)
	nodes := make([]node, 0, datasz)

	intern := func(name []byte) int {
		id := hash(name)

		if i, ok := index[id]; ok {
			return i
		}

		i := len(nodes)

		index[id] = i
		nodes = append(nodes, node{id: id})

		return i
	}

	for line := range bytes.SplitSeq(input[:len(input)-1], []byte{'\n'}) {
		name, tail, _ := bytes.Cut(line, []byte(" is "))
		id := intern(name)

		if xy, ok := bytes.CutPrefix(tail, []byte("at ")); ok {
			x, y := split(xy)
			nodes[id].point = point{x: x, y: y, known: true}

			continue
		}

		r := constraint{points: [3]int{id}}

		if tail, ok := bytes.CutPrefix(tail, []byte("between ")); ok {
			left, right, _ := bytes.Cut(tail, []byte(" and "))

			r.kind = midConstraint
			r.points[1], r.points[2] = intern(left), intern(right)
		} else {
			xy, src, _ := bytes.Cut(tail, []byte(" from "))

			x, y := split(xy)

			r.kind = offConstraint
			r.points[1], r.δx, r.δy = intern(src), x, y
		}

		rules = append(rules, r)
	}

	return nodes, rules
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

func (row *equation) add(index int, δc float64) {
	// insert and delete helpers for the sorted list of terms
	insert := func(i int, v float64) {
		row.terms = append(row.terms, term{})
		copy(row.terms[i+1:], row.terms[i:])
		row.terms[i] = term{index: index, value: v}
	}

	delete := func(i int) {
		copy(row.terms[i:], row.terms[i+1:])
		row.terms = row.terms[:len(row.terms)-1]
	}

	isZero := func(v float64) bool {
		const ε = 1e-9 // input is nice
		return math.Abs(v) < ε
	}

	var i int

	for i = 0; i < len(row.terms); i++ {
		if row.terms[i].index > index {
			break
		}

		if row.terms[i].index == index {
			row.terms[i].value += δc

			if isZero(row.terms[i].value) {
				delete(i)
			}

			return
		}
	}

	// if isZero(δc) { // not exercized in the input
	// 	return
	// }

	insert(i, δc)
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
			row.add(term.index, -fact*term.value)
		}

		row.x -= fact * other.x
		row.y -= fact * other.y
	}
}

func hash(name []byte) uint32 {
	var id uint32

	// five bits per letter preserve lexical order, with zero padding for short names
	for i := range name {
		id |= uint32(name[i]-'A'+1) << (25 - 5*i)
	}

	return id
}

func split(coords []byte) (int, int) {
	x, y, _ := bytes.Cut(coords, []byte{','})
	return atoi(x), atoi(y)
}

func atoi(s []byte) int {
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
