GOC = go build
GOV = go vet

DOWNLOAD = ../download/main.go
HEADER = ../header/main.go

EX = sample.txt
IN = input.txt

BIN = $(addprefix aoc,$(shell basename $(CURDIR)))
SRC = $(BIN).go

bench: input.txt
	GO111MODULE=off go test -run '^$$' -bench=. -benchmem

test: input.txt
	GO111MODULE=off go test

binrun: input.txt
	./$(BIN) < $(IN)

build: input.txt
	$(GOC) $(SRC)

check:
	$(GOV) $(SRC)

clean:
	go clean
	rm -f $(BIN)

header:
	@go run $(HEADER)

input.txt:
	@go run $(DOWNLOAD)

cpuprof: build
	./$(BIN) -cpuprofile=$(BIN).cpu.prof < $(IN)

memprof: build
	./$(BIN) -memprofile=$(BIN).mem.prof < $(IN)

run: input.txt
	go run ./$(SRC) < $(IN)

sample:
	go run ./$(SRC) < $(EX)


.PHONY: bench binrun build check clean cpuprof exemple header memprof run sample test
