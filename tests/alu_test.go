package tests

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"uvmassembler/src/app"
	"uvmassembler/src/vm"
)

// TestRemainderDemo проверяет все вычисления, соседние ячейки и неизменность машинного кода.
func TestRemainderDemo(t *testing.T) {
	source, err := os.ReadFile("../examples/stage4/remainder.asm")
	if err != nil {
		t.Fatal(err)
	}
	code := compileProgram(t, string(source))
	before := append([]byte{}, code...)
	memory, err := vm.Execute(code)
	if err != nil {
		t.Fatal(err)
	}
	var dump bytes.Buffer
	if err := memory.DumpCSV(&dump, 199, 205); err != nil {
		t.Fatal(err)
	}
	expected, err := os.ReadFile("../examples/stage4/remainder.expected.csv")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(dump.Bytes(), expected) || !bytes.Equal(code, before) {
		t.Fatalf("неверный дамп или изменённый код: %s", dump.String())
	}
}

// TestRemainderAliases проверяет чтение операндов и указателя до изменения назначения.
func TestRemainderAliases(t *testing.T) {
	cases := []struct {
		source  string
		address uint32
		want    uint32
	}{
		{"mem[0]=10\nmem[10]=17\nmem[11]=5\nmem[mem[0]]=mem[10]%mem[11]", 10, 2},
		{"mem[0]=11\nmem[10]=17\nmem[11]=5\nmem[mem[0]]=mem[10]%mem[11]", 11, 2},
		{"mem[0]=0\nmem[10]=17\nmem[11]=5\nmem[mem[0]]=mem[10]%mem[11]", 0, 2},
		{"mem[0]=5\nmem[10]=17\nmem[mem[0]]=mem[10]%mem[0]", 5, 2},
		{"mem[0]=17\nmem[11]=5\nmem[mem[0]]=mem[0]%mem[11]", 17, 2},
		{"mem[0]=20\nmem[10]=17\nmem[mem[0]]=mem[10]%mem[10]", 20, 0},
		{"mem[5]=5\nmem[mem[5]]=mem[5]%mem[5]", 5, 0},
		{"mem[11]=7\nmem[mem[0]]=mem[10]%mem[11]", 0, 0},
	}
	for _, test := range cases {
		memory, err := vm.Execute(compileProgram(t, test.source))
		if err != nil {
			t.Fatal(err)
		}
		checkCell(t, memory, test.address, test.want)
	}
}

// TestRemainderRawInstruction исполняет точные байты задания и следующую за ними команду.
func TestRemainderRawInstruction(t *testing.T) {
	code := compileProgram(t, "mem[972]=945\nmem[142]=142\nmem[69]=200")
	code = append(code, specMachineBytes()[3]...)
	code = append(code, compileProgram(t, "mem[201]=mem[200]")...)
	memory, err := vm.Execute(code)
	if err != nil {
		t.Fatal(err)
	}
	checkCell(t, memory, 200, 93)
	checkCell(t, memory, 201, 93)
	checkCell(t, memory, 972, 945)
	checkCell(t, memory, 142, 142)
	checkCell(t, memory, 69, 200)
}

// TestRemainderBoundaryValues проверяет крайний адрес и остаток при делителе 1 и равных операндах.
func TestRemainderBoundaryValues(t *testing.T) {
	source := "mem[268435455]=32767\nmem[1]=1\nmem[0]=200\n" +
		"mem[mem[0]]=mem[268435455]%mem[1]\nmem[0]=201\n" +
		"mem[mem[0]]=mem[268435455]%mem[268435455]"
	memory, err := vm.Execute(compileProgram(t, source))
	if err != nil {
		t.Fatal(err)
	}
	checkCell(t, memory, 200, 0)
	checkCell(t, memory, 201, 0)
	checkCell(t, memory, 268435455, 32767)
}

// TestRemainderZeroDivisor проверяет явный, незаписанный ноль и недопустимое выражение 0 % 0.
func TestRemainderZeroDivisor(t *testing.T) {
	for _, source := range []string{
		"mem[10]=5\nmem[11]=0\nmem[mem[0]]=mem[10]%mem[11]",
		"mem[10]=5\nmem[mem[0]]=mem[10]%mem[11]",
		"mem[mem[0]]=mem[10]%mem[11]",
	} {
		memory, err := vm.Execute(compileProgram(t, source))
		if memory != nil || err == nil || !strings.Contains(err.Error(), "деления на ноль") {
			t.Fatalf("ожидалась ошибка без частичной памяти: %v", err)
		}
	}
}

// TestRemainderCLI проверяет вычисление и сохранение результата через интерфейс интерпретатора.
func TestRemainderCLI(t *testing.T) {
	args, _, output := interpreterFixture(t,
		"mem[0]=2\nmem[10]=17\nmem[11]=5\nmem[mem[0]]=mem[10]%mem[11]")
	var stdout, stderr bytes.Buffer
	if code := app.RunInterpreter(args, &stdout, &stderr); code != wantSuccess || stderr.Len() != 0 {
		t.Fatalf("код=%d stderr=%q", code, stderr.String())
	}
	checkContent(t, output, []byte("address,value\n0,2\n1,0\n2,2\n"))
}

// TestZeroDivisorKeepsDump проверяет отсутствие нового CSV и сохранность прежнего при ошибке.
func TestZeroDivisorKeepsDump(t *testing.T) {
	args, _, output := interpreterFixture(t,
		"mem[10]=5\nmem[11]=0\nmem[0]=200\nmem[mem[0]]=mem[10]%mem[11]")
	checkInterpreterFailure(t, args)
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("CSV появился при ошибке: %v", err)
	}
	writeFixture(t, output, "прежний дамп")
	var stdout, stderr bytes.Buffer
	code := app.RunInterpreter(args, &stdout, &stderr)
	if code != wantError || stdout.Len() != 0 || !strings.Contains(stderr.String(), "смещение 18") {
		t.Fatalf("код=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	checkContent(t, output, []byte("прежний дамп"))
}
