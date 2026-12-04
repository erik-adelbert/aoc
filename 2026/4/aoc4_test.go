package main

import (
	"io"
	"os"
	"testing"
)

var result1, result2 int

func TestPattern(t *testing.T) {
	tests := []struct {
		word string
		want int
	}{
		{"", 0},
		{"????", 1},
		{"abcab", 3},
		{"a?b?", 3},
		{"abca", 3},
		{"abc", 3},
		{"\x00a", 1},
		{"a\x00", 2},
	}
	for _, tt := range tests {
		if got := period([]byte(tt.word)); got != tt.want {
			t.Errorf("pattern(%q) = %d, want %d", tt.word, got, tt.want)
		}
	}
}

func TestPatternAllocs(t *testing.T) {
	word := []byte("a?b?")
	if allocs := testing.AllocsPerRun(100, func() { period(word) }); allocs != 0 {
		t.Errorf("pattern allocated %g times per run, want 0", allocs)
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
