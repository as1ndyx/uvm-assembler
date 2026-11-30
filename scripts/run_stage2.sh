#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
make build
mkdir -p build
./bin/assembler -input examples/stage2/spec.asm -output build/program.bin -test > build/stage2.txt
diff -u examples/stage2/spec.expected build/stage2.txt
cat build/stage2.txt
test "$(wc -c < build/program.bin | tr -d ' ')" -eq 35

# Независимый эталон байтов из задания: сравнивается содержимое файла, а не только stdout.
expected_hex='3776a03d0000c35800001e040000005b0000360400001bc21100008a00008079000000'
actual_hex=$(od -An -v -tx1 build/program.bin | tr -d ' \n')
test "$actual_hex" = "$expected_hex"

cp build/program.bin build/before.bin
if ./bin/assembler -input examples/stage1/invalid.asm -output build/program.bin \
    > build/invalid.stdout 2> build/invalid.stderr; then
    echo 'Ошибка: неверная программа принята.' >&2
    exit 1
else
    result_code=$?
    test "$result_code" -eq 1
fi
cmp build/before.bin build/program.bin
test ! -s build/invalid.stdout
grep -q 'строка 2: поле B' build/invalid.stderr
echo 'Этап 2: все байты совпали; ошибка не изменила готовый файл. Результат: build/program.bin'
