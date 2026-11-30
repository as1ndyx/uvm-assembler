package tests

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"uvmassembler/src/app"
)

// interpreterFixture создаёт двоичный файл и стандартные аргументы дампа ячеек 0–2.
func interpreterFixture(t *testing.T, source string) ([]string, string, string) {
	t.Helper()
	directory := t.TempDir()
	input, output := filepath.Join(directory, "program.bin"), filepath.Join(directory, "dump.csv")
	if err := os.WriteFile(input, compileProgram(t, source), 0600); err != nil {
		t.Fatal(err)
	}
	return []string{"-input", input, "-output", output, "-start", "0", "-end", "2"}, input, output
}

// TestInterpreterCLI проверяет создание и замену CSV, размер диапазона и сохранность бинарного кода.
func TestInterpreterCLI(t *testing.T) {
	args, input, output := interpreterFixture(t, "mem[0]=5\nmem[2]=mem[0]")
	before, err := os.ReadFile(input)
	if err != nil {
		t.Fatal(err)
	}
	const runs = 2
	for run := 0; run < runs; run++ {
		var stdout, stderr bytes.Buffer
		code := app.RunInterpreter(args, &stdout, &stderr)
		if code != wantSuccess || stderr.Len() != 0 || !strings.Contains(stdout.String(), "0…2") {
			t.Fatalf("код=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
		}
		checkContent(t, output, []byte("address,value\n0,5\n1,0\n2,5\n"))
		checkContent(t, input, before)
	}
}

// TestInterpreterFlags проверяет обязательные аргументы, включительные границы и неверные значения.
func TestInterpreterFlags(t *testing.T) {
	args, _, _ := interpreterFixture(t, "mem[0]=1")
	cases := [][]string{
		nil, {"-input"}, {"-unknown"},
		{"-input", " ", "-output", "file", "-start", "0", "-end", "1"},
		{"-input", "file", "-start", "0", "-end", "1"},
		args[:4], args[:6],
	}
	for _, extra := range [][]string{
		{"extra"}, {"-start", "-1"}, {"-end", "-1"}, {"-start", "3", "-end", "2"},
		{"-start", "268435456"}, {"-end", "268435456"}, {"-end", "4294967296"},
		{"-end", "1000000"}, {"-start", "bad"}, {"-end", "9223372036854775808"},
	} {
		cases = append(cases, append(append([]string{}, args...), extra...))
	}
	for _, test := range cases {
		checkInterpreterFailure(t, test)
	}
}

// TestInterpreterHelp проверяет справку без обязательных путей и границ.
func TestInterpreterHelp(t *testing.T) {
	for _, flag := range []string{"-h", "-help"} {
		var stdout, stderr bytes.Buffer
		code := app.RunInterpreter([]string{flag}, &stdout, &stderr)
		if code != wantSuccess || !strings.Contains(stderr.String(), "-start") || stdout.Len() != 0 {
			t.Fatalf("справка: код=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
		}
	}
}

// TestInterpreterFailuresKeepDump проверяет ошибки декодирования после успешной команды и сохранность CSV.
func TestInterpreterFailuresKeepDump(t *testing.T) {
	args, input, output := interpreterFixture(t, "mem[0]=1")
	writeFixture(t, output, "прежний дамп")
	cases := [][]byte{
		nil, {31}, append(compileProgram(t, "mem[0]=1"), 23),
		bytes.Join(specMachineBytes(), nil),
	}
	for _, code := range cases {
		if err := os.WriteFile(input, code, 0600); err != nil {
			t.Fatal(err)
		}
		checkInterpreterFailure(t, args)
		checkContent(t, output, []byte("прежний дамп"))
	}
}

// TestInterpreterFileErrors проверяет чтение, запись и запрет перезаписи двоичного исходника.
func TestInterpreterFileErrors(t *testing.T) {
	args, input, output := interpreterFixture(t, "mem[0]=1")
	before, err := os.ReadFile(input)
	if err != nil {
		t.Fatal(err)
	}
	for _, extra := range [][]string{
		{"-input", input + ".missing"}, {"-input", filepath.Dir(input)},
		{"-output", output + "/missing.csv"}, {"-output", filepath.Dir(output)}, {"-output", input},
	} {
		checkInterpreterFailure(t, append(append([]string{}, args...), extra...))
	}
	checkContent(t, input, before)
}

// TestInterpreterStdoutError проверяет, что ошибка сообщения не удаляет уже записанный CSV.
func TestInterpreterStdoutError(t *testing.T) {
	args, _, output := interpreterFixture(t, "mem[0]=1")
	var stderr bytes.Buffer
	if code := app.RunInterpreter(args, brokenWriter{}, &stderr); code != wantError {
		t.Fatalf("ошибка stdout потеряна: %d", code)
	}
	checkContent(t, output, []byte("address,value\n0,1\n1,0\n2,0\n"))
}

// checkInterpreterFailure проверяет код 1, пустой stdout и наличие сообщения в stderr.
func checkInterpreterFailure(t *testing.T, args []string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := app.RunInterpreter(args, &stdout, &stderr)
	if code != wantError || stdout.Len() != 0 || stderr.Len() == 0 {
		t.Fatalf("аргументы %v: код=%d stdout=%q stderr=%q", args, code, stdout.String(), stderr.String())
	}
}
