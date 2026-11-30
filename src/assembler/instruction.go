// Package assembler разбирает алгебраический язык УВМ варианта №22.
package assembler

import "fmt"

// Коды операций соответствуют полю A в спецификации УВМ.
const (
	OpLoad  uint32 = 23
	OpRead  uint32 = 3
	OpWrite uint32 = 0
	OpMod   uint32 = 2
)

// Разрядности полей задают допустимые значения операндов без знака.
const (
	constantBits = 15
	addressBits  = 28
	offsetBits   = 9
)

// MaxAddress — наибольший адрес данных, представимый 28-битным полем УВМ.
const MaxAddress uint32 = 1<<addressBits - 1

// Instruction хранит поля одной команды без упаковки в машинные байты.
// Поле D используется только у записи в память и взятия остатка.
type Instruction struct {
	A uint32
	B uint32
	C uint32
	D uint32
}

// String возвращает поля в порядке спецификации, включая нулевое D при необходимости.
func (instruction Instruction) String() string {
	fields := fmt.Sprintf("A=%d, B=%d, C=%d", instruction.A, instruction.B, instruction.C)
	if instruction.A == OpWrite || instruction.A == OpMod {
		fields += fmt.Sprintf(", D=%d", instruction.D)
	}
	return fields
}
