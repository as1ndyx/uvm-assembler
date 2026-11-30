package assembler

import (
	"fmt"
	"io"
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
