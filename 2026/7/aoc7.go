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

	points := make([]uint32, 0, len(pts))
	nknown := 0

	for p, coord := range pts {
		if coord.known {
			nknown++
		}
		if p != shovel && p != X {
			points = append(points, p)
		}
	}

	slices.Sort(points)

	points = append(points, shovel, X)

	index := make(map[uint32]int, len(points))
	for i, id := range points {
		index[id] = i
	}

	basis := make([]*equation, len(points))
	rows := make([]equation, nknown+len(rules))
	next := 0
	for i, id := range points {
		if p := pts[id]; p.known {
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

	// Target variables are last, so their pivot rows cannot depend on other points.
	targets := [2][2]float64{}

	xi, si := len(points)-1, len(points)-2 // indices of target variables (X and SHOVEL)

	for i := xi; i >= si; i-- {
		row := basis[i]

		res := &targets[i-si]
		res[0], res[1] = row.x, row.y

		for _, term := range row.terms {
			if term.index == i {
				continue
			}

			dep := &targets[term.index-si]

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

const (
	offConstraint = 'o'
	midConstraint = 'm'
)

type constraint struct {
	kind   byte
	points [3]uint32
	δx, δy int
}

const datasz = 1024

func parse(input string) (map[uint32]point, []constraint) {
	points := make(map[uint32]point, datasz)
	rules := make([]constraint, 0, datasz)

	for line := range strings.SplitSeq(input[:len(input)-1], "\n") {
		name, tail, _ := strings.Cut(line, " is ")
		id := pointID(name)

		if cs, ok := strings.CutPrefix(tail, "at "); ok {
			x, y := coords(cs)
			points[id] = point{x: x, y: y, known: true}

			continue
		}

		c := constraint{points: [3]uint32{id}}

		if tail, ok := strings.CutPrefix(tail, "between "); ok {
			left, right, _ := strings.Cut(tail, " and ")

			c.kind = midConstraint
			c.points[1], c.points[2] = pointID(left), pointID(right)
		} else {
			cs, src, _ := strings.Cut(tail, " from ")

			x, y := coords(cs)

			c.kind = offConstraint
			c.points[1], c.δx, c.δy = pointID(src), x, y
		}

		for _, p := range c.points {
			if p != 0 {
				if _, ok := points[p]; !ok {
					points[p] = point{}
				}
			}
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

	for i < len(row.terms) && row.terms[i].index < index {
		i++
	}

	if i < len(row.terms) && row.terms[i].index == index {
		value := row.terms[i].value + delta

		row.terms[i].value = value
		if math.Abs(value) < 1e-12 {
			copy(row.terms[i:], row.terms[i+1:])
			row.terms = row.terms[:len(row.terms)-1]
		}

		return
	}

	if math.Abs(delta) < 1e-12 {
		return
	}

	row.terms = append(row.terms, term{})
	copy(row.terms[i+1:], row.terms[i:])
	row.terms[i] = term{index: index, value: delta}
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
