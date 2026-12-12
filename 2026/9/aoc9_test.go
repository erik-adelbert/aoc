package main

import (
	"bytes"
	"io"
	"os"
	"testing"
)

var result1, result2 int

func TestSolveExamples(t *testing.T) {
	tests := []struct {
		input        string
		part1, part2 int
	}{
		{"...#..\n......\nF...F.\nL..7..\n......\n...#..\n", 290521, 662985},
		{"..........\n.|.F..|...\n..|....-..\n...L.F-..J\nL...#...-.\n.....-...|\n..7#L..|..\n|.........\n..||..-.-.\n..........\n", 1853455, 2663193},
	}
	for _, tt := range tests {
		got1, got2 := solve([]byte(tt.input))
		if got1 != tt.part1 || got2 != tt.part2 {
			t.Fatalf("got (%d, %d), want (%d, %d)", got1, got2, tt.part1, tt.part2)
		}
	}
}

func TestTracePairs(t *testing.T) {
	input := []byte("...#..\n......\nF...F.\nL..7..\n......\n...#..\n")
	p := parse(input)
	original := bytes.Clone(p.masks)
	p.propagate()
	p.solve()
	// if !p.solve() {
	// 	t.Fatal("expected trace-pair deduction to solve the puzzle")
	// }
	checkLoop(t, p)
	for y := 1; y < p.h-1; y++ {
		for x := 1; x < p.w-1; x++ {
			i := y*p.w + x
			m := p.masks[i]
			if (p.known[i] && original[i] != m) || (!p.known[i] && m == 0) {
				t.Fatalf("invalid tile %d", i)
			}
		}
	}
	if got := p.score(); got != 662985 {
		t.Fatalf("got score %d, want 662985", got)
	}
}

func checkLoop(t *testing.T, p *puzzle) {
	t.Helper()
	start, traces := -1, 0
	for i, m := range p.masks {
		if m == 0 {
			continue
		}
		if m&(m-1) != 0 {
			t.Fatalf("undecided tile %d: %b", i, m)
		}
		traces++
		start = i
	}
	if start < 0 {
		t.Fatal("no traces")
	}
	seen := make([]bool, len(p.masks))
	stack := []int{start}
	count := 0
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[i] {
			continue
		}
		seen[i] = true
		count++
		e := commons[p.masks[i]]
		for k, offset := range [4]int{-p.w, 1, p.w, -1} {
			j := i + offset
			if e&(1<<k) == 0 {
				continue
			}
			if p.masks[j] == 0 || commons[p.masks[j]]&(1<<((k+2)%4)) == 0 {
				t.Fatalf("broken connection at tile %d, direction %d", i, k)
			}
			stack = append(stack, j)
		}
	}
	if count != traces {
		t.Fatalf("loop covers %d of %d trace tiles", count, traces)
	}
}

var puzzleResult *puzzle
var scoreResult int

func phaseInput(b *testing.B) []byte {
	b.Helper()
	input, err := os.ReadFile("input.txt")
	if err != nil {
		b.Fatal(err)
	}
	return input
}

func clonePuzzle(p *puzzle) *puzzle {
	clone := *p
	clone.masks = append([]uint8(nil), p.masks...)
	return &clone
}

func BenchmarkPhaseParse(b *testing.B) {
	input := phaseInput(b)
	b.ReportAllocs()

	for b.Loop() {
		puzzleResult = parse(input)
	}
}

func BenchmarkPhaseDeduction(b *testing.B) {
	p := parse(phaseInput(b))
	b.ReportAllocs()

	for b.Loop() {
		b.StopTimer()
		copy := clonePuzzle(p)
		b.StartTimer()
		copy.propagate()
		puzzleResult = copy
	}
}

func BenchmarkPhasePart2Solve(b *testing.B) {
	p := parse(phaseInput(b))
	p.propagate()
	b.ReportAllocs()

	for b.Loop() {
		b.StopTimer()
		copy := clonePuzzle(p)
		b.StartTimer()
		copy.solve()
		// if !copy.solve() {
		// 	b.Fatal("trace-pair deduction could not complete the loop")
		// }
		puzzleResult = copy
	}
}

func BenchmarkPhaseScore(b *testing.B) {
	p := parse(phaseInput(b))
	p.propagate()
	b.ReportAllocs()

	for b.Loop() {
		scoreResult = p.score()
	}
}

func BenchmarkPhaseFinalScore(b *testing.B) {
	p := parse(phaseInput(b))
	p.propagate()
	p.solve()

	b.ReportAllocs()
	for b.Loop() {
		scoreResult = p.score()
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
