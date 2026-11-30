package vm

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"uvmassembler/src/assembler"
)

// MaxDumpCells ограничивает один CSV миллионом ячеек, включая нулевые.
const MaxDumpCells = 1_000_000

// ValidateRange проверяет включительный диапазон дампа и ограничение его размера.
func ValidateRange(start, end uint32) error {
	if start > end || end > assembler.MaxAddress {
		return fmt.Errorf("диапазон должен удовлетворять 0 <= start <= end <= %d", assembler.MaxAddress)
	}
	if uint64(end)-uint64(start)+1 > MaxDumpCells {
		return fmt.Errorf("дамп не может содержать больше %d ячеек", MaxDumpCells)
	}
	return nil
}

// DumpCSV записывает заголовок address,value и все ячейки диапазона в порядке адресов.
// Обе границы включаются; незаписанные ячейки выводятся как нули.
func (memory *Memory) DumpCSV(writer io.Writer, start, end uint32) error {
	if err := ValidateRange(start, end); err != nil {
		return err
	}
	output := csv.NewWriter(writer)
	if err := output.Write([]string{"address", "value"}); err != nil {
		return err
	}
	for address := start; address <= end; address++ {
		row := []string{strconv.FormatUint(uint64(address), 10), strconv.FormatUint(uint64(memory.cells[address]), 10)}
		if err := output.Write(row); err != nil {
			return err
		}
	}
	output.Flush()
	return output.Error()
}
