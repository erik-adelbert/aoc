package main

import (
	"io"
	"os"
	"slices"
	"testing"
)

var result1, result2 int

func TestPackedSolve(t *testing.T) {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		t.Fatal(err)
	}
	if a, b := solve(input); a != 7920 || b != 1912 {
		t.Fatalf("real input = %d, %d; want 7920, 1912", a, b)
	}
	for _, tt := range []struct {
		input        string
		want1, want2 int
	}{
		{"", 0, 0},
		{"\n\n", 0, 0},
		{"r?o", 3, 3},
		{"r\n\n?o\n", 2, 3},
		{"???????\no", 2, 1},
		{"????????\no", 2, 1},
		{"?????????\no", 2, 1},
		{"???????????????\no", 2, 1},
	} {
		in := []byte(tt.input)
		original := slices.Clone(in)
		if a, b := solve(in); a != tt.want1 || b != tt.want2 {
			t.Errorf("solve(%q) = %d, %d; want %d, %d", tt.input, a, b, tt.want1, tt.want2)
		}
		if !slices.Equal(in, original) {
			t.Errorf("solve(%q) modified its input", tt.input)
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
