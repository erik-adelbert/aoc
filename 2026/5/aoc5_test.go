package main

import (
	"io"
	"os"
	"strconv"
	"testing"
)

var result1, result2 int

func TestSlowRep(t *testing.T) {
	tests := []struct {
		v        int
		from, to int
		want     int16
	}{
		{0, 0, 9, 9},
		{0, 1, 9, 0},
		{1001, 0, 9, 1991},
		{1010, 1, 0, 0},
		{12345, 3, 9, 12945},
	}
	for _, tt := range tests {
		if got := rep(tt.v, tt.from, tt.to); got != tt.want {
			t.Errorf("slowrep(%d, %d, %d) = %d, want %d", tt.v, tt.from, tt.to, got, tt.want)
		}
	}
}

func TestRep(t *testing.T) {
	for from := range 10 {
		for to := range 10 {
			table := &reps[from][to]
			for v := range 10000 {
				if got, want := replace(int16(v), table), rep(v, from, to); got != want {
					t.Fatalf("rep(%d, %d, %d) = %d, want %d", v, from, to, got, want)
				}
			}
		}
	}
}

func TestOctal(t *testing.T) {
	for v := 0; v <= 4095; v++ {
		want, err := strconv.Atoi(strconv.FormatInt(int64(v), 8))
		if err != nil {
			t.Fatal(err)
		}
		if got := octal(int16(v)); int(got) != want {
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
		{"[1] [7] [1->0]", 3806, 164920},
		{"[9] [*9]", 3627, 68985},
		{"[9] [oct]", 1393, 518259},
		{"[9] [/2] [0->1]", 1381, 6030239},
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
