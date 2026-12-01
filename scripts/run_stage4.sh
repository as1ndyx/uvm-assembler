#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
make build
mkdir -p build/stage4
./bin/assembler -input examples/stage4/remainder.asm -output build/stage4/remainder.bin
./bin/interpreter -input build/stage4/remainder.bin -output build/stage4/remainder.csv -start 199 -end 205
diff -u examples/stage4/remainder.expected.csv build/stage4/remainder.csv
cat build/stage4/remainder.csv

# При нулевом делителе прежний успешный дамп должен остаться неизменным.
./bin/assembler -input examples/stage4/zero-divisor.asm -output build/stage4/zero-divisor.bin
cp build/stage4/remainder.csv build/stage4/before.csv
if ./bin/interpreter -input build/stage4/zero-divisor.bin -output build/stage4/remainder.csv -start 199 -end 205 \
    > build/stage4/error.stdout 2> build/stage4/error.stderr; then
    echo 'Ошибка: программа с нулевым делителем завершилась успешно.' >&2
    exit 1
else
    result_code=$?
    test "$result_code" -eq 1
fi
cmp build/stage4/before.csv build/stage4/remainder.csv
test ! -s build/stage4/error.stdout
grep -q 'смещение 18: остаток от деления на ноль: mem\[11\] = 0' build/stage4/error.stderr
echo 'Этап 4: остатки совпадают с эталоном, нулевой делитель не меняет готовый CSV.'
