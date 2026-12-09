package main

import (
	"bytes"
	"io"
	"os"
	"reflect"
	"testing"
)

var result1, result2 int

func TestLabel(t *testing.T) {
	p := parse([]byte("..#.\n#..#\n.#.L\n"))
	got := label(p)
	want := [][]int{{0, 1, 5, 6, 10}, {3}, {8}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	got[0] = append(got[0], 99)
	if got[1][0] != 3 {
		t.Fatalf("appending to one area modified another: %v", got)
	}
	if got := label(parse([]byte("F-7\n|#|\nL-J\n"))); !reflect.DeepEqual(got, [][]int{}) {
		t.Fatalf("got %v for a fully decided board", got)
	}
}

func TestLabelLargeArea(t *testing.T) {
	const size = 1<<16 + 1
	areas := label(parse(bytes.Repeat([]byte{'.'}, size)))
	if len(areas) != 1 || len(areas[0]) != size {
		t.Fatal("large connected area was not fully labeled")
	}
}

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

func TestPruneCycles(t *testing.T) {
	p := parse([]byte("...#..\n......\nF...F.\nL..7..\n......\n...#..\n"))
	p.propagate()
	s := newSolver(p)
	if !s.prune() {
		t.Fatal("expected cycle deduction to solve the puzzle")
	}
	checkLoop(t, p)
	if got := p.score(); got != 662985 {
		t.Fatalf("got score %d, want 662985", got)
	}
}

func TestPruneCyclesFallback(t *testing.T) {
	input := ".7.....F..\n..........\n|..|.....|\n|....F-.-.\n.-..#..-..\n.--.F-7..|\n|.7#...||.\n.|.F7|L..J\n..........\nL.LJ.....J\n"
	p := parse([]byte(input))
	original := bytes.Clone(p.masks)
	p.propagate()
	before := bytes.Clone(p.masks)
	s := newSolver(p)
	if s.prune() {
		t.Fatal("expected cycle deduction to need backtracking")
	}
	if bytes.Equal(before, p.masks) {
		t.Fatal("expected cycle deduction to make progress")
	}
	s.solve()
	checkLoop(t, p)
	for i, m := range p.masks {
		if (p.known[i] && m != original[i]) || (!p.known[i] && m == 0) {
			t.Fatalf("invalid tile %d", i)
		}
	}
}

func TestStabilize(t *testing.T) {
	input := bytes.Repeat([]byte("..........\n.|.F..|...\n..|....-..\n...L.F-..J\nL...#...-.\n.....-...|\n..7#L..|..\n|.........\n..||..-.-.\n..........\n"), 5)
	serial, parallel := parse(input), parse(input)
	serial.deduce()
	parallel.propagate()
	if !bytes.Equal(serial.masks, parallel.masks) {
		t.Fatal("parallel deduction differs from serial deduction")
	}
}

func TestDeduceOneBounds(t *testing.T) {
	p := parse([]byte("...\n...\n...\n...\n...\n"))
	var scratch scratch
	p.deduceOne(2, 3, 1, 4, &scratch)

	for row := range p.h {
		for col := range p.w {
			mask := p.masks[row*p.w+col]
			if (row == 0 || row == 4) && mask != 63 {
				t.Fatalf("changed tile outside bounds at (%d, %d)", col, row)
			}
			if (row == 1 || row == 3) && col != 1 && mask == 63 {
				t.Fatalf("did not propagate within bounds to (%d, %d)", col, row)
			}
		}
	}
}

func TestDeduceLargeIndex(t *testing.T) {
	p := parse(bytes.Repeat([]byte{'.'}, 1<<16+1))
	p.deduce()
	for i, mask := range p.masks {
		if mask != 0 {
			t.Fatalf("tile %d was not fully deduced", i)
		}
	}
}

func TestDeduceScratchReuse(t *testing.T) {
	inputs := []string{
		"...#..\n......\nF...F.\nL..7..\n......\n...#..\n",
		"..........\n.|.F..|...\n..|....-..\n...L.F-..J\nL...#...-.\n.....-...|\n..7#L..|..\n|.........\n..||..-.-.\n..........\n",
		"...#..\n......\nF...F.\nL..7..\n......\n...#..\n",
	}
	var scratch scratch
	for _, input := range inputs {
		want, got := parse([]byte(input)), parse([]byte(input))
		want.deduce()
		scratch.queue = append(scratch.queue, -1)
		for i := range scratch.queued {
			scratch.queued[i] = true
		}
		got.deduceOne(0, got.h, 0, got.h, &scratch)
		if !bytes.Equal(got.masks, want.masks) {
			t.Fatal("reused scratch produced different deduction")
		}
	}
}

func TestDeduceRetainsGrownQueue(t *testing.T) {
	input := []byte("...#..\n......\nF...F.\nL..7..\n......\n...#..\n")
	p := parse(input)
	var buf scratch
	p.deduceOne(0, p.h, 0, p.h, &buf)
	if cap(buf.queue) <= len(p.masks) {
		t.Fatal("expected queue to grow")
	}
	first := &buf.queue[:cap(buf.queue)][0]

	p = parse(input)
	p.deduceOne(0, p.h, 0, p.h, &buf)
	if first != &buf.queue[:cap(buf.queue)][0] {
		t.Fatal("grown queue was not reused")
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
		for k, neighbor := range p.adj[i] {
			j := int(neighbor)
			if e&(1<<k) == 0 {
				continue
			}
			if j < 0 || p.masks[j] == 0 || commons[p.masks[j]]&(1<<((k+2)%4)) == 0 {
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
var solverResult *solver
var areaResult [][]int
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

func BenchmarkPhaseSetup(b *testing.B) {
	p := parse(phaseInput(b))
	p.propagate()
	b.ReportAllocs()

	for b.Loop() {
		solverResult = newSolver(p)
	}
}

func BenchmarkPhaseLabel(b *testing.B) {
	p := parse(phaseInput(b))
	p.propagate()
	b.ReportAllocs()

	for b.Loop() {
		areaResult = label(p)
	}
}

func BenchmarkPhasePart2Solve(b *testing.B) {
	p := parse(phaseInput(b))
	p.propagate()
	b.ReportAllocs()

	for b.Loop() {
		b.StopTimer()
		s := newSolver(clonePuzzle(p))
		b.StartTimer()
		if !s.prune() {
			s.solve()
		}
		solverResult = s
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
	s := newSolver(p)
	if !s.prune() {
		s.solve()
	}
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
