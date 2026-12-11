package main

import (
	"io"
	"math/rand"
	"os"
	"strings"
	"testing"
)

var result1, result2 int

const sample = `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359
`

func TestSolveSample(t *testing.T) {
	if a, b := solve([]byte(sample), 2026); a != 3545 || b != 40 {
		t.Fatalf("got (%d, %d), want (3545, 40)", a, b)
	}
}

func TestSolveSampleWhitespace(t *testing.T) {
	input := strings.ReplaceAll(strings.TrimSuffix(sample, "\n"), " ", "\t")
	if a, b := solve([]byte(input), 2026); a != 3545 || b != 40 {
		t.Fatalf("got (%d, %d), want (3545, 40)", a, b)
	}
}

func TestCountUnconditionalOperations(t *testing.T) {
	ops := []op{
		{sign: 1, c: 2, mode: '<', y: 0},
		{sign: -1, c: 4},
		{sign: 1, c: -2},
	}
	for _, tt := range []struct{ target, want int }{{-3, 1}, {0, 1}, {1, 2}, {2, 2}, {5, 1}, {6, 0}} {
		if got := count(ops, 5, tt.target); got != tt.want {
			t.Errorf("target %d: got %d, want %d", tt.target, got, tt.want)
		}
	}
}

func TestPart2AgainstBruteForce(t *testing.T) {
	random := rand.New(rand.NewSource(11))
	for range 80 {
		var ops []op
		bound := 2026
		for range 8 {
			o := op{sign: 1, c: random.Intn(41) - 20}
			if random.Intn(2) == 0 {
				o.sign = -1
				o.c += 4052
			}
			switch random.Intn(3) {
			case 1:
				o.mode = '<'
			case 2:
				o.mode = '>'
			}
			o.y = 2026 + random.Intn(81) - 40
			bound += max(o.c, -o.c)
			ops = append(ops, o)
		}

		want := 0
		for x := -bound; x <= bound; x++ {
			value := x
			for _, o := range ops {
				value = o.eval(value)
			}
			if value == 2026 {
				want++
			}
		}
		if got := count(ops, bound, 2026); got != want {
			t.Fatalf("got %d, want %d for %+v", got, want, ops)
		}
	}
}

func TestDeltasAgainstBruteForce(t *testing.T) {
	random := rand.New(rand.NewSource(12))
	for range 250 {
		bound := 10
		var ops []op
		for range 12 {
			o := op{sign: 1, c: random.Intn(17) - 8, y: random.Intn(31) - 15}
			if random.Intn(2) == 0 {
				o.sign = -1
			}
			switch random.Intn(3) {
			case 1:
				o.mode = '<'
			case 2:
				o.mode = '>'
			}
			ops = append(ops, o)
		}

		want := make(map[int]int)
		for x := -bound; x <= bound; x++ {
			value := x
			for _, o := range ops {
				value = o.eval(value)
			}
			want[value]++
		}
		for target := -30; target <= 30; target++ {
			if got := count(ops, bound, target); got != want[target] {
				t.Fatalf("target %d: got %d, want %d for %+v", target, got, want[target], ops)
			}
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
		result1, result2 = solve(input, 2026)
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
