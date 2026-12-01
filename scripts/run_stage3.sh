#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
make build
mkdir -p build/stage3
./bin/assembler -input examples/stage3/copy.asm -output build/stage3/copy.bin
./bin/interpreter -input build/stage3/copy.bin -output build/stage3/copy.csv -start 198 -end 206
diff -u examples/stage3/copy.expected.csv build/stage3/copy.csv
cat build/stage3/copy.csv
./bin/interpreter -input build/stage3/copy.bin -output build/stage3/source.csv -start 100 -end 104
diff -u examples/stage3/source.expected.csv build/stage3/source.csv

echo 'Этап 3: массив скопирован, исходник не изменён, CSV совпадает с эталоном.'
