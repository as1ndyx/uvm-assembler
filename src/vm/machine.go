package vm

import (
	"fmt"

	"uvmassembler/src/assembler"
)

// Execute выполняет команды последовательно до конца двоичного файла.
// Счётчик pc измеряется в байтах, память данных создаётся заново при каждом запуске.
// Код доступен только для чтения; при ошибке частичная память не возвращается.
func Execute(code []byte) (*Memory, error) {
	if len(code) == 0 {
		return nil, fmt.Errorf("двоичная программа пуста")
	}
	memory := &Memory{}
	for pc := 0; pc < len(code); {
		instruction, size, err := assembler.DecodeInstruction(code[pc:])
		if err == nil {
			err = memory.execute(instruction)
		}
		if err != nil {
			return nil, fmt.Errorf("смещение %d: %w", pc, err)
		}
		pc += size
	}
	return memory, nil
}

// execute выполняет одну из трёх базовых операций над памятью.
// Код A=2 распознаётся декодером, но его выполнение относится к этапу 4.
func (memory *Memory) execute(instruction assembler.Instruction) error {
	switch instruction.A {
	case assembler.OpLoad:
		return memory.Write(instruction.C, instruction.B)
	case assembler.OpRead:
		return memory.copyValue(instruction.B, instruction.C)
	case assembler.OpWrite:
		return memory.writeIndirect(instruction)
	default:
		return fmt.Errorf("операция A=%d ещё не поддерживается: остаток относится к этапу 4", instruction.A)
	}
}

// writeIndirect вычисляет адрес как mem[C]+D до изменения памяти.
// Сумма считается в uint64, чтобы переполнение не превратилось в допустимый адрес.
func (memory *Memory) writeIndirect(instruction assembler.Instruction) error {
	base, err := memory.Read(instruction.C)
	if err != nil {
		return err
	}
	address := uint64(base) + uint64(instruction.D)
	if address > uint64(assembler.MaxAddress) {
		return fmt.Errorf("косвенный адрес %d выходит за диапазон 0…%d", address, assembler.MaxAddress)
	}
	return memory.copyValue(instruction.B, uint32(address))
}
