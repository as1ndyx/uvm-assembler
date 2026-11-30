// Package vm исполняет машинные команды УВМ варианта №22.
package vm

import (
	"fmt"

	"uvmassembler/src/assembler"
)

// Memory хранит данные отдельно от машинного кода, по 28-битным адресам.
// Разреженная карта не требует выделять весь массив из 2^28 ячеек.
// Незаписанная ячейка равна нулю; нулевое значение Memory готово к работе.
type Memory struct {
	cells map[uint32]uint32
}

// Read возвращает значение ячейки и проверяет границу адресного пространства.
func (memory *Memory) Read(address uint32) (uint32, error) {
	if address > assembler.MaxAddress {
		return 0, fmt.Errorf("адрес %d выходит за диапазон 0…%d", address, assembler.MaxAddress)
	}
	return memory.cells[address], nil
}

// Write записывает значение, выделяя карту при первой записи.
// Нули удаляются из карты, но при чтении и в дампе остаются полноценными значениями.
func (memory *Memory) Write(address, value uint32) error {
	if address > assembler.MaxAddress {
		return fmt.Errorf("адрес %d выходит за диапазон 0…%d", address, assembler.MaxAddress)
	}
	if memory.cells == nil {
		memory.cells = make(map[uint32]uint32)
	}
	if value == 0 {
		delete(memory.cells, address)
	} else {
		memory.cells[address] = value
	}
	return nil
}

// copyValue переносит текущее значение источника в назначение, в том числе в ту же ячейку.
func (memory *Memory) copyValue(source, destination uint32) error {
	value, err := memory.Read(source)
	if err != nil {
		return err
	}
	return memory.Write(destination, value)
}
