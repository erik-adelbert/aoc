package main

import (
	"io"
	"os"
	"testing"
)

func TestSolveSample(t *testing.T) {
	input, err := os.ReadFile("sample.txt")
	if err != nil {
		t.Fatal(err)
	}

	if got1, got2 := solve(input); got1 != 186276 || got2 != 193050 {
		t.Fatalf("solve(sample) = %d, %d; want 186276, 193050", got1, got2)
	}
}

var result1, result2 uint32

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
