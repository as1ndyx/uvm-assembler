package tests

import (
	"math/rand"
	"testing"

	"uvmassembler/src/assembler"
)

// TestDecodeSpecification проверяет чтение эталонов задания без вызова кодировщика.
func TestDecodeSpecification(t *testing.T) {
	want := []assembler.Instruction{
		{A: 23, B: 945, C: 986}, {A: 3, B: 710, C: 527},
		{A: 0, B: 728, C: 539, D: 216}, {A: 2, B: 142, C: 69, D: 972},
	}
	for index, code := range specMachineBytes() {
		withTail := append(append([]byte{}, code...), 0xFF)
		got, size, err := assembler.DecodeInstruction(withTail)
		if err != nil || got != want[index] || size != len(code) {
			t.Fatalf("команда %d: %+v, размер %d, %v", index, got, size, err)
		}
	}
}

// TestDecodeTruncated отклоняет каждый усечённый префикс всех четырёх команд.
func TestDecodeTruncated(t *testing.T) {
	for _, code := range specMachineBytes() {
		for size := 0; size < len(code); size++ {
			_, consumed, err := assembler.DecodeInstruction(code[:size])
			if err == nil || consumed != 0 {
				t.Fatalf("принята неполная команда %X: размер %d, %v", code[:size], consumed, err)
			}
		}
	}
}

// TestDecodeInvalid отклоняет неизвестный код и ненулевые биты заполнения.
func TestDecodeInvalid(t *testing.T) {
	cases := [][]byte{
		{31}, {3, 0, 0, 0, 0, 0, 0, 0x20},
		{0, 0, 0, 0, 0, 0, 0, 0, 0x40},
		{2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2},
	}
	for _, code := range cases {
		if _, _, err := assembler.DecodeInstruction(code); err == nil {
			t.Fatalf("принята неверная команда %X", code)
		}
	}
}

// TestDecodeHighBits проверяет максимальные поля и отдельный бит 88 команды остатка.
func TestDecodeHighBits(t *testing.T) {
	cases := []assembler.Instruction{
		{A: 23, B: 32767, C: 268435455}, {A: 3, B: 268435455, C: 268435455},
		{A: 0, B: 268435455, C: 268435455, D: 511},
		{A: 2, B: 268435455, C: 268435455, D: 268435455}, {A: 2, D: 134217728},
	}
	for _, want := range cases {
		got, _, err := assembler.DecodeInstruction(referenceBytes(want))
		if err != nil || got != want {
			t.Fatalf("получено %+v, %v; ожидалось %+v", got, err, want)
		}
	}
}

// TestDecodeReference сравнивает декодер с 400 командами независимого упаковщика big.Int.
func TestDecodeReference(t *testing.T) {
	const samples = 100
	random := rand.New(rand.NewSource(22))
	for _, opcode := range []uint32{23, 3, 0, 2} {
		for index := 0; index < samples; index++ {
			want := randomInstruction(random, opcode)
			got, _, err := assembler.DecodeInstruction(referenceBytes(want))
			if err != nil || got != want {
				t.Fatalf("получено %+v, %v; ожидалось %+v", got, err, want)
			}
		}
	}
}
