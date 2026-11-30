package assembler

import "fmt"

// DecodeInstruction читает одну команду из начала data и возвращает её длину.
// Хвост data относится к следующим командам и здесь не разбирается.
func DecodeInstruction(data []byte) (Instruction, int, error) {
	if len(data) == 0 {
		return Instruction{}, 0, fmt.Errorf("нет байтов команды")
	}
	const opcodeMask = 1<<opcodeBits - 1
	opcode := uint32(data[0] & opcodeMask)
	widths, ok := layouts[opcode]
	if !ok {
		return Instruction{}, 0, fmt.Errorf("неизвестный код операции A=%d", opcode)
	}
	totalBits := 0
	for _, width := range widths {
		totalBits += width
	}
	size := (totalBits + bitsPerByte - 1) / bitsPerByte
	if err := validateCommandBytes(data, size, totalBits); err != nil {
		return Instruction{}, 0, err
	}
	instruction := Instruction{}
	fields := []*uint32{&instruction.A, &instruction.B, &instruction.C, &instruction.D}
	offset := 0
	for index, width := range widths {
		*fields[index] = getBits(data, offset, width)
		offset += width
	}
	return instruction, size, nil
}

// validateCommandBytes отклоняет усечённые команды и ненулевые неиспользованные биты.
func validateCommandBytes(data []byte, size, totalBits int) error {
	if len(data) < size {
		return fmt.Errorf("усечённая команда: нужно %d байт, осталось %d", size, len(data))
	}
	usedBits := totalBits % bitsPerByte
	if usedBits != 0 && data[size-1]>>usedBits != 0 {
		return fmt.Errorf("ненулевые неиспользованные биты команды")
	}
	return nil
}

// getBits восстанавливает значение поля из little-endian, включая биты за границей uint64.
func getBits(data []byte, offset, width int) uint32 {
	var value uint32
	for bit := 0; bit < width; bit++ {
		position := offset + bit
		value |= uint32((data[position/bitsPerByte]>>(position%bitsPerByte))&1) << bit
	}
	return value
}
