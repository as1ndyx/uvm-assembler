package assembler

import "fmt"

// Размер байта и кода операции определяют расположение полей в машинной команде.
const (
	bitsPerByte = 8
	opcodeBits  = 5
)

// layouts задаёт ширины полей A, B, C, D; нулевая ширина означает отсутствие поля.
var layouts = map[uint32][4]int{
	OpLoad:  {opcodeBits, constantBits, addressBits, 0},
	OpRead:  {opcodeBits, addressBits, addressBits, 0},
	OpWrite: {opcodeBits, addressBits, addressBits, offsetBits},
	OpMod:   {opcodeBits, addressBits, addressBits, addressBits},
}

// Encode переводит программу в байтовые команды, сохраняя их порядок и границы.
// При неверном внутреннем представлении частичный машинный код не возвращается.
func Encode(program []Instruction) ([][]byte, error) {
	commands := make([][]byte, 0, len(program))
	for index, instruction := range program {
		command, err := EncodeInstruction(instruction)
		if err != nil {
			return nil, fmt.Errorf("команда %d: %w", index+1, err)
		}
		commands = append(commands, command)
	}
	return commands, nil
}

// EncodeInstruction упаковывает поля в little-endian без ограничения команды 64 битами.
// Неиспользованные старшие биты последнего байта остаются нулевыми.
func EncodeInstruction(instruction Instruction) ([]byte, error) {
	widths, ok := layouts[instruction.A]
	if !ok {
		return nil, fmt.Errorf("неизвестный код операции A=%d", instruction.A)
	}
	values := [4]uint32{instruction.A, instruction.B, instruction.C, instruction.D}
	if err := validateFields(values, widths); err != nil {
		return nil, err
	}
	totalBits := 0
	for _, width := range widths {
		totalBits += width
	}
	command := make([]byte, (totalBits+bitsPerByte-1)/bitsPerByte)
	offset := 0
	for index, width := range widths {
		putBits(command, values[index], offset, width)
		offset += width
	}
	return command, nil
}

// validateFields повторно проверяет данные, созданные напрямую без текстового парсера.
// У загрузки и чтения значение отсутствующего поля D должно быть нулевым.
func validateFields(values [4]uint32, widths [4]int) error {
	const fieldNames = "ABCD"
	for index, width := range widths {
		maximum := uint32(1)<<width - 1
		if values[index] > maximum {
			return fmt.Errorf("поле %c: требуется значение от 0 до %d", fieldNames[index], maximum)
		}
	}
	return nil
}

// putBits переносит отдельные биты поля в байты, начиная с его младшего бита.
// Так поле D корректно пересекает границу 64 бит в командах длиной 9 и 12 байт.
func putBits(command []byte, value uint32, offset, width int) {
	for bit := 0; bit < width; bit++ {
		position := offset + bit
		command[position/bitsPerByte] |= byte((value>>bit)&1) << (position % bitsPerByte)
	}
}
