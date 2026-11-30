package assembler

import (
	"fmt"
	"regexp"
	"strconv"
)

// operand связывает захваченное число с полем команды и его разрядностью.
type operand struct {
	name  string
	group int
	bits  int
}

// rule описывает одну форму присваивания и порядок получения полей B, C, D.
type rule struct {
	opcode   uint32
	pattern  *regexp.Regexp
	operands []operand
}

// Числа и обращения к памяти образуют общий синтаксис всех четырёх правил.
const (
	number = `([0-9]+)`
	memory = `mem\s*\[\s*` + number + `\s*\]`
)

// rules сопоставляет запись на языке ассемблера с полями спецификации.
// В остатке левый операнд попадает в D, правый — в B, адрес указателя — в C.
var rules = []rule{
	{OpLoad, regexp.MustCompile(`^` + memory + `\s*=\s*` + number + `$`),
		[]operand{{"B", 2, constantBits}, {"C", 1, addressBits}}},
	{OpRead, regexp.MustCompile(`^` + memory + `\s*=\s*` + memory + `$`),
		[]operand{{"B", 2, addressBits}, {"C", 1, addressBits}}},
	{OpWrite, regexp.MustCompile(`^mem\s*\[\s*` + memory + `\s*\+\s*` + number +
		`\s*\]\s*=\s*` + memory + `$`),
		[]operand{{"B", 3, addressBits}, {"C", 1, addressBits}, {"D", 2, offsetBits}}},
	{OpMod, regexp.MustCompile(`^mem\s*\[\s*` + memory + `\s*\]\s*=\s*` + memory +
		`\s*%\s*` + memory + `$`),
		[]operand{{"B", 3, addressBits}, {"C", 1, addressBits}, {"D", 2, addressBits}}},
}

// parseLine распознаёт одну команду; неизвестная форма присваивания считается ошибкой.
func parseLine(line string) (Instruction, error) {
	for _, syntax := range rules {
		matches := syntax.pattern.FindStringSubmatch(line)
		if matches != nil {
			return buildInstruction(syntax, matches)
		}
	}
	return Instruction{}, fmt.Errorf("неизвестная команда или неверный синтаксис: %q", line)
}

// buildInstruction проверяет разрядности и переносит операнды в поля команды.
// Числа читаются по основанию 10: ведущий ноль не означает восьмеричную запись.
func buildInstruction(syntax rule, matches []string) (Instruction, error) {
	instruction := Instruction{A: syntax.opcode}
	fields := []*uint32{&instruction.B, &instruction.C, &instruction.D}
	for index, field := range syntax.operands {
		value, err := strconv.ParseUint(matches[field.group], 10, field.bits)
		if err != nil {
			maximum := uint64(1)<<field.bits - 1
			return Instruction{}, fmt.Errorf("поле %s: требуется целое число от 0 до %d", field.name, maximum)
		}
		*fields[index] = uint32(value)
	}
	return instruction, nil
}
