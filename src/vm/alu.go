package vm

import (
	"fmt"

	"uvmassembler/src/assembler"
)

// remainder вычисляет mem[D] % mem[B] и записывает результат в mem[mem[C]].
// Оба операнда и указатель читаются до записи: назначение может совпадать с ними.
// При нулевом делителе память не изменяется; остаток для uint32 всегда неотрицателен.
func (memory *Memory) remainder(instruction assembler.Instruction) error {
	dividend, err := memory.Read(instruction.D)
	if err != nil {
		return err
	}
	divisor, err := memory.Read(instruction.B)
	if err != nil {
		return err
	}
	if divisor == 0 {
		return fmt.Errorf("остаток от деления на ноль: mem[%d] = 0", instruction.B)
	}
	destination, err := memory.Read(instruction.C)
	if err != nil {
		return err
	}
	return memory.Write(destination, dividend%divisor)
}
