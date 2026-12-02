package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestSolveGreedyDistance(t *testing.T) {
	tests := []struct {
		name string
		in   string
		d1   int
		d2   int
	}{
		{"sample", "obbvb\n", 16, 25},
		{"start color and gaps", "oryvr\n", 12, 25},
		{"more than 255 occurrences", strings.Repeat("r", 300) + "\n", 1800, 1800},
		{"empty", "\n", 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d1, d2 := solve([]byte(tt.in))
			if d1 != tt.d1 || d2 != tt.d2 {
				t.Fatalf("solve(%q) = %d, %d; want %d, %d", tt.in, d1, d2, tt.d1, tt.d2)
			}
		})
	}
}

var result1, result2 int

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
