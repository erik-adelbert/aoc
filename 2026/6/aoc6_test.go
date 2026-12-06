package main

import (
	"fmt"
	"io"
	"os"
	"testing"
)

var result1 int
var result2 point

func TestSolveExample(t *testing.T) {
	input := []byte("7-8\n6-9,8\n1-4,6\n5-7,6,2\n9-2,4\n3-1\n8-3,7")
	center, p := solve(input, 7, [3]point{{11, 20}, {10, 22}, {12, 20}})
	if center != 6 || p != (point{12, 22}) {
		t.Fatalf("solve = (%d, %v), want (6, {12 22})", center, p)
	}
}

func TestSolveWhitespace(t *testing.T) {
	input := []byte("\r\n7-8\t6-9,8\r\n1-4,6\n5-7,6,2\n9-2,4\n3-1\n8-3,7")
	center, p := solve(input, 7, [3]point{{11, 20}, {10, 22}, {12, 20}})
	if center != 6 || p != (point{12, 22}) {
		t.Fatalf("solve = (%d, %v), want (6, {12 22})", center, p)
	}
}

func TestSolveFiveByFive(t *testing.T) {
	ids := [5][5]int{
		{1, 2, 6, 4, 5},
		{3, 7, 8, 9, 10},
		{11, 12, 13, 14, 15},
		{16, 17, 18, 19, 20},
		{21, 22, 23, 24, 25},
	}
	var input []byte
	for y, row := range ids {
		for x, id := range row {
			if x < len(row)-1 {
				input = fmt.Appendf(input, "%d-%d\n", id, row[x+1])
			}
			if y < len(ids)-1 {
				input = fmt.Appendf(input, "%d-%d\n", id, ids[y+1][x])
			}
		}
	}
	center, p := solve(input, 25, [3]point{{-9, 20}, {-9, 19}, {-10, 20}})
	if center != 13 || p != (point{-13, 16}) {
		t.Fatalf("solve = (%d, %v), want (13, {-13 16})", center, p)
	}
}

/*
func TestSolveIDAboveHint(t *testing.T) {
	input := []byte("7-8\n6-3000,8\n1-4,6\n5-7,6,2\n3000-2,4\n3-1\n8-3")
	center, p := solve(input, 7, [3]point{{11, 20}, {10, 22}, {12, 20}})
	if center != 6 || p != (point{12, 22}) {
		t.Fatalf("solve = (%d, %v), want (6, {12 22})", center, p)
	}
}
*/

func TestSolveInput(t *testing.T) {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		t.Fatal(err)
	}
	center, p := solve(input, 2026, [3]point{{47, 30}, {29, 59}, {56, 35}})
	if center != 1196 || p != (point{46, 40}) {
		t.Fatalf("solve = (%d, %v), want (1196, {46 40})", center, p)
	}
}

func TestPrint(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	stdout := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = stdout }()

	print(1196, 46, -40)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if string(output) != "1196 46,-40\n" {
		t.Fatalf("output = %q, want %q", output, "1196 46,-40\n")
	}
}

func BenchmarkSolve(b *testing.B) {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	for b.Loop() {
		result1, result2 = solve(input, 2026, [3]point{{47, 30}, {29, 59}, {56, 35}})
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
