package assembler

import (
	"fmt"
	"io"
	"strings"
)

// Print выводит по одной команде на строку в формате тестов спецификации.
func Print(writer io.Writer, program []Instruction) error {
	for _, instruction := range program {
		if _, err := fmt.Fprintln(writer, instruction.String()); err != nil {
			return fmt.Errorf("вывод промежуточного представления: %w", err)
		}
	}
	return nil
}

// PrintBytes выводит машинные команды в шестнадцатеричном формате спецификации.
// Каждая строка соответствует одной команде, включая нулевые старшие байты.
func PrintBytes(writer io.Writer, commands [][]byte) error {
	for _, command := range commands {
		parts := make([]string, len(command))
		for index, value := range command {
			parts[index] = fmt.Sprintf("0x%02X", value)
		}
		if _, err := fmt.Fprintln(writer, strings.Join(parts, ", ")); err != nil {
			return fmt.Errorf("вывод машинного кода: %w", err)
		}
	}
	return nil
}
