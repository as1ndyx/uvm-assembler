.PHONY: build run test vet fmt demo clean

build:
	mkdir -p bin
	go build -o bin/assembler ./src

run:
	go run ./src -input examples/stage1/spec.asm -output build/program.bin -test

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w src tests

demo:
	./scripts/run_stage1.sh

clean:
	rm -rf bin build coverage.out
