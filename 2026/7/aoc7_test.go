package main

import (
	"bytes"
	"io"
	"math"
	"os"
	"reflect"
	"testing"
)

func TestHash(t *testing.T) {
	names := []string{"A", "AA", "AAAAAA", "AAAAAB", "AAAAAZ", "AAAAB", "AAZ", "AB", "AZ", "B", "SHOVEL", "X", "Z", "ZZZZZZ"}
	var previous uint32
	for _, name := range names {
		id := hash([]byte(name))
		if id <= previous {
			t.Errorf("hash(%q) = %d, not greater than %d", name, id, previous)
		}
		previous = id
	}
}

func TestParse(t *testing.T) {
	input := []byte("B is +17,-161 from A\nD is between E and B\nA is at 10606,13707\nE is at 0,0\n" +
		"F is +0,+0 from A\nG is between A and A\n")
	original := bytes.Clone(input)
	points, constraints := parse(input)
	wantPoints := []node{
		{id: hash([]byte("B"))},
		{id: hash([]byte("A")), point: point{x: 10606, y: 13707, known: true}},
		{id: hash([]byte("D"))},
		{id: hash([]byte("E")), point: point{known: true}},
		{id: hash([]byte("F"))},
		{id: hash([]byte("G"))},
	}
	wantConstraints := []constraint{
		{kind: offConstraint, points: [3]int{0, 1}, δx: 17, δy: -161},
		{kind: midConstraint, points: [3]int{2, 3, 0}},
		{kind: offConstraint, points: [3]int{4, 1}},
		{kind: midConstraint, points: [3]int{5, 1, 1}},
	}
	if !reflect.DeepEqual(points, wantPoints) || !reflect.DeepEqual(constraints, wantConstraints) {
		t.Fatalf("parse = (%v, %v); want (%v, %v)", points, constraints, wantPoints, wantConstraints)
	}
	if !bytes.Equal(input, original) {
		t.Fatal("parse modified its input")
	}
}

func TestParseInput(t *testing.T) {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		t.Fatal(err)
	}
	points, constraints := parse(input)
	if len(constraints) != 670 {
		t.Errorf("got %d constraints, want 670", len(constraints))
	}
	found := false
	for _, p := range points {
		if p.id == hash([]byte("SHOVEL")) {
			found = true
			break
		}
	}
	if !found {
		t.Error("missing SHOVEL")
	}
	if shovel, barrel := solve(input); shovel != (point{x: 14615, y: 12431, known: true}) || barrel != (point{x: 13231, y: 15187, known: true}) {
		t.Errorf("solve = (%+v, %+v), want (14615,12431) and (13231,15187)", shovel, barrel)
	}
}

func TestSolve(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantA, wantB int
		wantC, wantD int
	}{
		{
			name: "example",
			input: "A is at 10606,13707\nB is +17,-161 from A\n" +
				"C is -91,+60 from D\nE is at 10379,13888\n" +
				"G is +0,-0 from H\nSHOVEL is between F and C\n" +
				"F is at 9960,13817\nD is between E and B\nX is at 0,0\n",
			wantA: 10185, wantB: 13797,
		},
		{
			name: "reverse offset and midpoint",
			input: "SHOVEL is +2,-3 from B\nB is between A and C\n" +
				"C is +4,+2 from D\nD is at 6,8\nA is at 2,4\nX is at 0,0\n",
			wantA: 8, wantB: 4,
		},
		{
			name:  "reverse midpoint",
			input: "A is between SHOVEL and B\nA is at 3,5\nB is at 8,4\nX is at 0,0\n",
			wantA: -2, wantB: 6,
		},
		{
			name:  "reverse offset",
			input: "A is +3,-2 from SHOVEL\nA is at 10,10\nX is at 0,0\n",
			wantA: 7, wantB: 12,
		},
		{
			name: "simultaneous equations with an unrelated free variable",
			input: "A is at 4,8\nA is between X and B\n" +
				"X is between B and C\nC is +6,+0 from A\n" +
				"SHOVEL is +2,+3 from X\nU is +1,+0 from V\n",
			wantA: 8, wantB: 11, wantC: 6, wantD: 8,
		},
		{
			name: "fractional intermediate points",
			input: "A is at 0,0\nB is at 1,1\nF is between A and B\n" +
				"E is +1,+1 from F\nX is between F and E\nSHOVEL is +2,-1 from X\n",
			wantA: 3, wantB: 0, wantC: 1, wantD: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shovel, barrel := solve([]byte(tt.input))
			wantShovel := point{x: tt.wantA, y: tt.wantB, known: true}
			wantBarrel := point{x: tt.wantC, y: tt.wantD, known: true}
			if shovel != wantShovel || barrel != wantBarrel {
				t.Errorf("solve = (%+v, %+v), want (%+v, %+v)",
					shovel, barrel, wantShovel, wantBarrel)
			}
		})
	}
}

func TestEquationTerms(t *testing.T) {
	row := &equation{}
	row.init(0, 0)
	for _, index := range []int{9, 3, 5, 1, 4, 0} {
		row.add(index, 1)
	}
	row.add(3, -1)
	row.add(4, 1)

	want := []term{{0, 1}, {1, 1}, {4, 2}, {5, 1}, {9, 1}}
	if !reflect.DeepEqual(row.terms, want) {
		t.Errorf("terms = %v, want %v", row.terms, want)
	}

	basis := make([]*equation, 10)
	gauss(basis, row)
	other := &equation{}
	other.init(0, 0)
	other.add(0, 1)
	other.add(2, 1)
	gauss(basis, other)
	want = []term{{1, 1}, {2, -1}, {4, 2}, {5, 1}, {9, 1}}
	if !reflect.DeepEqual(basis[1].terms, want) {
		t.Errorf("eliminated terms = %v, want %v", basis[1].terms, want)
	}
}

func TestEliminateUnitFactors(t *testing.T) {
	for _, tt := range []struct {
		factor float64
		wantX  float64
		wantY  float64
	}{
		{1, 5.0 / 3, 7.0 / 3},
		{-1, 11.0 / 5, 17.0 / 5},
	} {
		basis := make([]*equation, 2)
		first := &equation{}
		first.init(3, 5)
		first.add(0, 2)
		first.add(1, 1)
		gauss(basis, first)

		second := &equation{}
		second.init(4, 6)
		second.add(0, tt.factor)
		second.add(1, 2)
		gauss(basis, second)
		if gotX, gotY := basis[1].x, basis[1].y; math.Abs(gotX-tt.wantX) > 1e-12 || math.Abs(gotY-tt.wantY) > 1e-12 {
			t.Errorf("factor %g: got (%g, %g), want (%g, %g)", tt.factor, gotX, gotY, tt.wantX, tt.wantY)
		}
	}
}

var result1, result2 point

func BenchmarkSolve(b *testing.B) {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	for b.Loop() {
		result1, result2 = solve(input)
	}
}

func BenchmarkMain(b *testing.B) {
	input, err := os.Open("input.txt")
	if err != nil {
		b.Fatal(err)
	}
	defer input.Close()

	output, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		b.Fatal(err)
	}
	defer output.Close()

	stdin, stdout := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = input, output
	defer func() {
		os.Stdin, os.Stdout = stdin, stdout
	}()

	b.ReportAllocs()
	for b.Loop() {
		if _, err := input.Seek(0, io.SeekStart); err != nil {
			b.Fatal(err)
		}
		main()
	}
}
