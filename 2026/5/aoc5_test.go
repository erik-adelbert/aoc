package main

import (
	"io"
	"os"
	"strconv"
	"testing"
)

var result1, result2 int

func TestOctal(t *testing.T) {
	button := op{id: 'o'}
	for v := 0; v <= 4095; v++ {
		want, err := strconv.Atoi(strconv.FormatInt(int64(v), 8))
		if err != nil {
			t.Fatal(err)
		}
		if got := button.apply(int16(v)); int(got) != want {
			t.Fatalf("oct(%d) = %d, want %d", v, got, want)
		}
	}
}

func TestSolveReachability(t *testing.T) {
	tests := []struct {
		input        string
		part1, part2 int
	}{
		{"[9] [*9] [/2] [1->9] [oct] [bksp]", 4268, 35332647},
		{"[7]", 861, 8638},
	}
	for _, tt := range tests {
		part1, part2 := solve([]byte(tt.input))
		if part1 != tt.part1 || part2 != tt.part2 {
			t.Errorf("solve(%q) = (%d, %d), want (%d, %d)", tt.input, part1, part2, tt.part1, tt.part2)
		}
	}
}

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
