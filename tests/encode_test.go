package tests

import (
	"bytes"
	"math/big"
	"math/rand"
	"os"
	"strings"
	"testing"

	"uvmassembler/src/assembler"
)

// specMachineBytes содержит независимые эталоны, переписанные из задания варианта №22.
func specMachineBytes() [][]byte {
	return [][]byte{
		{0x37, 0x76, 0xA0, 0x3D, 0x00, 0x00},
		{0xC3, 0x58, 0x00, 0x00, 0x1E, 0x04, 0x00, 0x00},
		{0x00, 0x5B, 0x00, 0x00, 0x36, 0x04, 0x00, 0x00, 0x1B},
		{0xC2, 0x11, 0x00, 0x00, 0x8A, 0x00, 0x00, 0x80, 0x79, 0x00, 0x00, 0x00},
	}
}

// TestMachineSpecification проверяет весь путь от текста до байтов и их форматирования.
func TestMachineSpecification(t *testing.T) {
	source, err := os.ReadFile("../examples/stage2/spec.asm")
	if err != nil {
		t.Fatal(err)
	}
	program, err := assembler.Parse(bytes.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	commands, err := assembler.Encode(program)
	if err != nil {
		t.Fatal(err)
	}
	for index, expected := range specMachineBytes() {
		if !bytes.Equal(commands[index], expected) {
			t.Fatalf("команда %d: %X вместо %X", index, commands[index], expected)
		}
	}
	var output bytes.Buffer
	if err := assembler.PrintBytes(&output, commands); err != nil {
		t.Fatal(err)
	}
	expected, err := os.ReadFile("../examples/stage2/spec.expected")
	if err != nil {
		t.Fatal(err)
	}
	if output.String()+"Размер двоичного файла: 35 байт\n" != string(expected) {
		t.Fatalf("неверный формат байтов: %s", output.String())
	}
}

// TestMachineBoundaries проверяет максимумы, нули, длины команд и незанятые старшие биты.
func TestMachineBoundaries(t *testing.T) {
	cases := []struct {
		instruction assembler.Instruction
		want        []byte
	}{
		{assembler.Instruction{A: 23}, []byte{0x17, 0, 0, 0, 0, 0}},
		{assembler.Instruction{A: 3}, []byte{3, 0, 0, 0, 0, 0, 0, 0}},
		{assembler.Instruction{A: 0}, make([]byte, 9)},
		{assembler.Instruction{A: 2}, []byte{2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}},
		{assembler.Instruction{A: 23, B: 32767, C: 268435455}, []byte{0xF7, 255, 255, 255, 255, 255}},
		{assembler.Instruction{A: 3, B: 268435455, C: 268435455},
			[]byte{0xE3, 255, 255, 255, 255, 255, 255, 0x1F}},
		{assembler.Instruction{A: 0, B: 268435455, C: 268435455, D: 511},
			[]byte{0xE0, 255, 255, 255, 255, 255, 255, 255, 0x3F}},
		{assembler.Instruction{A: 2, B: 268435455, C: 268435455, D: 268435455},
			[]byte{0xE2, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 1}},
		{assembler.Instruction{A: 0, D: 8}, []byte{0, 0, 0, 0, 0, 0, 0, 0, 1}},
		{assembler.Instruction{A: 2, D: 134217728}, []byte{2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1}},
	}
	for _, test := range cases {
		got, err := assembler.EncodeInstruction(test.instruction)
		if err != nil || !bytes.Equal(got, test.want) {
			t.Fatalf("%+v: %X, %v; ожидалось %X", test.instruction, got, err, test.want)
		}
	}
}

// TestInvalidMachineFields запрещает неизвестные коды, переполнение и лишнее поле D.
func TestInvalidMachineFields(t *testing.T) {
	cases := []assembler.Instruction{
		{A: 31}, {A: 32}, {A: 23, B: 32768}, {A: 23, C: 268435456}, {A: 23, D: 1},
		{A: 3, B: 268435456}, {A: 3, C: 268435456}, {A: 3, D: 1},
		{A: 0, B: 268435456}, {A: 0, C: 268435456}, {A: 0, D: 512},
		{A: 2, B: 268435456}, {A: 2, C: 268435456}, {A: 2, D: 268435456},
	}
	for _, instruction := range cases {
		program := []assembler.Instruction{{A: 23, B: 1}, instruction}
		got, err := assembler.Encode(program)
		if err == nil || got != nil || !strings.Contains(err.Error(), "команда 2") {
			t.Fatalf("%+v: ожидалась ошибка команды 2 без частичного результата, получено %v", instruction, err)
		}
	}
}

// TestMachineReference сравнивает упаковку со сдвигами big.Int для 400 воспроизводимых команд.
func TestMachineReference(t *testing.T) {
	const sampleCount = 100
	random := rand.New(rand.NewSource(22))
	for _, opcode := range []uint32{23, 3, 0, 2} {
		for sample := 0; sample < sampleCount; sample++ {
			instruction := randomInstruction(random, opcode)
			got, err := assembler.EncodeInstruction(instruction)
			want := referenceBytes(instruction)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("%+v: %X, %v; ожидалось %X", instruction, got, err, want)
			}
		}
	}
}

// randomInstruction создаёт допустимые операнды по независимым границам из задания.
func randomInstruction(random *rand.Rand, opcode uint32) assembler.Instruction {
	const addressMask = 268435455
	instruction := assembler.Instruction{A: opcode, B: random.Uint32() & addressMask}
	instruction.C = random.Uint32() & addressMask
	switch opcode {
	case assembler.OpLoad:
		instruction.B &= 32767
	case assembler.OpWrite:
		instruction.D = random.Uint32() & 511
	case assembler.OpMod:
		instruction.D = random.Uint32() & addressMask
	}
	return instruction
}

// referenceBytes вычисляет команду целиком через big.Int, независимо от побитового упаковщика.
func referenceBytes(instruction assembler.Instruction) []byte {
	positions := []uint{0, 5, 33, 61}
	sizes := map[uint32]int{23: 6, 3: 8, 0: 9, 2: 12}
	if instruction.A == assembler.OpLoad {
		positions[2] = 20
	}
	packed := new(big.Int)
	for index, value := range []uint32{instruction.A, instruction.B, instruction.C, instruction.D} {
		part := new(big.Int).SetUint64(uint64(value))
		packed.Or(packed, part.Lsh(part, positions[index]))
	}
	bigEndian := packed.Bytes()
	result := make([]byte, sizes[instruction.A])
	for index, value := range bigEndian {
		result[len(bigEndian)-1-index] = value
	}
	return result
}

// TestMachineOutputError проверяет передачу ошибки записи шестнадцатеричного вывода.
func TestMachineOutputError(t *testing.T) {
	if err := assembler.PrintBytes(brokenWriter{}, specMachineBytes()); err == nil {
		t.Fatal("ошибка вывода потеряна")
	}
}
