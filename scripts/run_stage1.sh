#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
# Исходный CLI первого этапа сохранён в stage-1; здесь проверяется его парсер.
go test ./tests -run 'Test(Specification|SyntaxFeatures|FieldBoundaries|Overflow|InvalidSyntax|InputErrors)$' -v
