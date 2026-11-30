package assembler

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// MaxLineBytes ограничивает размер строки, включая комментарий, одним мебибайтом.
const MaxLineBytes = 1 << 20

// Parse читает программу целиком и сохраняет порядок команд.
// При ошибке возвращается её номер строки; частичная программа не выдаётся.
func Parse(reader io.Reader) ([]Instruction, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(nil, MaxLineBytes)
	program := make([]Instruction, 0)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line, err := cleanLine(scanner.Text(), lineNumber)
		if err != nil {
			return nil, err
		}
		if line == "" {
			continue
		}
		instruction, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("строка %d: %w", lineNumber, err)
		}
		program = append(program, instruction)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("чтение строки %d: %w", lineNumber+1, err)
	}
	if len(program) == 0 {
		return nil, fmt.Errorf("программа не содержит команд")
	}
	return program, nil
}

// cleanLine проверяет UTF-8, удаляет начальный BOM, комментарий и внешние пробелы.
// Знаки # и ; начинают комментарий в любом месте строки.
func cleanLine(line string, lineNumber int) (string, error) {
	const firstLine = 1
	if !utf8.ValidString(line) {
		return "", fmt.Errorf("строка %d: неверная кодировка UTF-8", lineNumber)
	}
	if lineNumber == firstLine {
		line = strings.TrimPrefix(line, "\uFEFF")
	}
	if index := strings.IndexAny(line, "#;"); index >= 0 {
		line = line[:index]
	}
	return strings.TrimSpace(line), nil
}
