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

# Остаток должен явно отклоняться до четвёртого этапа, сохраняя старый дамп.
./bin/assembler -input examples/stage2/spec.asm -output build/stage3/unsupported.bin
cp build/stage3/copy.csv build/stage3/before.csv
if ./bin/interpreter -input build/stage3/unsupported.bin -output build/stage3/copy.csv -start 198 -end 206 \
    > build/stage3/error.stdout 2> build/stage3/error.stderr; then
    echo 'Ошибка: операция этапа 4 была выполнена.' >&2
    exit 1
else
    result_code=$?
    test "$result_code" -eq 1
fi
cmp build/stage3/before.csv build/stage3/copy.csv
test ! -s build/stage3/error.stdout
grep -q 'этапу 4' build/stage3/error.stderr
echo 'Этап 3: массив скопирован, исходник не изменён, CSV совпадает с эталоном.'
