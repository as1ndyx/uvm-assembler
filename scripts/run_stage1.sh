#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
make build
temporary_dir=$(mktemp -d)
trap 'rm -rf "$temporary_dir"' EXIT HUP INT TERM

./bin/assembler -input examples/stage1/spec.asm -output "$temporary_dir/program.bin" -test \
    > "$temporary_dir/actual.txt"
diff -u examples/stage1/spec.expected "$temporary_dir/actual.txt"
cat "$temporary_dir/actual.txt"
test ! -e "$temporary_dir/program.bin"

if ./bin/assembler -input examples/stage1/invalid.asm -output "$temporary_dir/program.bin" \
    > "$temporary_dir/stdout.txt" 2> "$temporary_dir/stderr.txt"; then
    echo 'Ошибка: неверная программа была принята.' >&2
    exit 1
else
    result_code=$?
    test "$result_code" -eq 1
fi
test ! -s "$temporary_dir/stdout.txt"
grep -q 'строка 2: поле B' "$temporary_dir/stderr.txt"
echo 'Этап 1: поля совпадают со спецификацией, неверная программа отклонена.'
