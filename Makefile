.PHONY: build run test vet fmt demo demo-parser clean

build:
	mkdir -p bin
	go build -o bin/assembler ./src

run:
	mkdir -p build
	go run ./src -input examples/stage2/spec.asm -output build/program.bin -test

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w src tests

demo:
	./scripts/run_stage2.sh

demo-parser:
	./scripts/run_stage1.sh

clean:
	rm -rf bin build coverage.out
