package tests

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"uvmassembler/src/assembler"
	"uvmassembler/src/vm"
)

// compileProgram собирает тестовую программу для проверок исполнения.
func compileProgram(t *testing.T, source string) []byte {
	t.Helper()
	program, err := assembler.Parse(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	commands, err := assembler.Encode(program)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.Join(commands, nil)
}

// TestCopyArray исполняет демонстрационный бинарный код и проверяет оба массива и соседей.
func TestCopyArray(t *testing.T) {
	source, err := os.ReadFile("../examples/stage3/copy.asm")
	if err != nil {
		t.Fatal(err)
	}
	code := compileProgram(t, string(source))
	before := append([]byte{}, code...)
	memory, err := vm.Execute(code)
	if err != nil {
		t.Fatal(err)
	}
	const sourceStart, destinationStart = 100, 200
	for index, value := range []uint32{17, 0, 32767, 945, 22} {
		checkCell(t, memory, sourceStart+uint32(index), value)
		checkCell(t, memory, destinationStart+uint32(index), value)
	}
	for _, address := range []uint32{99, 105, 199, 205, assembler.MaxAddress} {
		checkCell(t, memory, address, 0)
	}
	if !bytes.Equal(code, before) {
		t.Fatal("исполнение изменило память команд")
	}
}

// TestMemoryCommands проверяет обнуление, косвенную адресацию и совпадающие адреса.
func TestMemoryCommands(t *testing.T) {
	cases := []struct {
		source  string
		address uint32
		want    uint32
	}{
		{"mem[0]=0\nmem[1]=32767\nmem[2]=mem[1]", 2, 32767},
		{"mem[4]=7\nmem[4]=mem[9]", 4, 0},
		{"mem[5]=11\nmem[5]=mem[5]", 5, 11},
		{"mem[5]=100\nmem[7]=19\nmem[mem[5]+511]=mem[7]", 611, 19},
		{"mem[7]=19\nmem[mem[5]+0]=mem[7]", 0, 19},
		{"mem[10]=10\nmem[1]=123\nmem[mem[10]+0]=mem[1]", 10, 123},
		{"mem[5]=100\nmem[mem[5]+0]=mem[5]", 100, 100},
		{"mem[268435455]=21\nmem[0]=mem[268435455]", 0, 21},
	}
	for _, test := range cases {
		memory, err := vm.Execute(compileProgram(t, test.source))
		if err != nil {
			t.Fatal(err)
		}
		checkCell(t, memory, test.address, test.want)
	}
}

// TestExecuteRawBytes проверяет цикл исполнения без использования парсера и кодировщика.
func TestExecuteRawBytes(t *testing.T) {
	code := []byte{0x37, 0x76, 0xA0, 0x3D, 0, 0}
	memory, err := vm.Execute(code)
	if err != nil {
		t.Fatal(err)
	}
	checkCell(t, memory, 986, 945)
}

// TestExecutionErrors проверяет неизвестные, усечённые и ошибочные команды и смещения.
func TestExecutionErrors(t *testing.T) {
	valid := compileProgram(t, "mem[0]=1")
	cases := []struct {
		code []byte
		text string
	}{
		{nil, "пуста"}, {[]byte{31}, "смещение 0"},
		{append(append([]byte{}, valid...), 31), "смещение 6"},
		{append(append([]byte{}, valid...), 23), "усечённая команда"},
		{[]byte{3, 0, 0, 0, 0, 0, 0, 0x20}, "неиспользованные биты"},
		{bytes.Join(specMachineBytes(), nil), "смещение 23"},
		{compileProgram(t, "mem[mem[0]]=mem[1]%mem[2]"), "деления на ноль"},
	}
	for _, test := range cases {
		memory, err := vm.Execute(test.code)
		if memory != nil || err == nil || !strings.Contains(err.Error(), test.text) {
			t.Fatalf("ожидалась ошибка %q без частичной памяти: %v", test.text, err)
		}
	}
}

// TestMemoryIsolation проверяет чистую память нового запуска и отсутствие связи с предыдущим.
func TestMemoryIsolation(t *testing.T) {
	first, err := vm.Execute(compileProgram(t, "mem[5]=100"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := vm.Execute(compileProgram(t, "mem[0]=mem[5]"))
	if err != nil {
		t.Fatal(err)
	}
	checkCell(t, first, 5, 100)
	checkCell(t, second, 5, 0)
	checkCell(t, second, 0, 0)
}

// TestMemoryBounds проверяет крайние адреса и запрет выхода за адресное пространство.
func TestMemoryBounds(t *testing.T) {
	memory := &vm.Memory{}
	checkCell(t, memory, assembler.MaxAddress, 0)
	if err := memory.Write(assembler.MaxAddress, 32767); err != nil {
		t.Fatal(err)
	}
	checkCell(t, memory, assembler.MaxAddress, 32767)
	if err := memory.Write(assembler.MaxAddress, 0); err != nil {
		t.Fatal(err)
	}
	checkCell(t, memory, assembler.MaxAddress, 0)
	if _, err := memory.Read(assembler.MaxAddress + 1); err == nil {
		t.Fatal("принят адрес вне памяти")
	}
	if err := memory.Write(assembler.MaxAddress+1, 1); err == nil {
		t.Fatal("выполнена запись вне памяти")
	}
}

// checkCell сравнивает ячейку данных с ожидаемым значением.
func checkCell(t *testing.T, memory *vm.Memory, address, expected uint32) {
	t.Helper()
	got, err := memory.Read(address)
	if err != nil || got != expected {
		t.Fatalf("mem[%d]=%d, %v; ожидалось %d", address, got, err, expected)
	}
}
