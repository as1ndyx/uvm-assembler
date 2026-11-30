package tests

import (
	"bytes"
	"encoding/csv"
	"testing"

	"uvmassembler/src/assembler"
	"uvmassembler/src/vm"
)

// TestDumpCSV проверяет заголовок, обе границы, порядок строк и незаписанные нули.
func TestDumpCSV(t *testing.T) {
	memory, err := vm.Execute(compileProgram(t, "mem[10]=17\nmem[12]=3"))
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := memory.DumpCSV(&output, 9, 13); err != nil {
		t.Fatal(err)
	}
	const expected = "address,value\n9,0\n10,17\n11,0\n12,3\n13,0\n"
	if output.String() != expected {
		t.Fatalf("неверный CSV: %q", output.String())
	}
	rows, err := csv.NewReader(&output).ReadAll()
	const expectedRows = 6
	if err != nil || len(rows) != expectedRows {
		t.Fatalf("CSV не читается штатным декодером: %v, %v", rows, err)
	}
}

// TestDumpSingleCell проверяет дамп одного адреса на обоих краях пространства.
func TestDumpSingleCell(t *testing.T) {
	memory := &vm.Memory{}
	for _, address := range []uint32{0, assembler.MaxAddress} {
		var output bytes.Buffer
		if err := memory.DumpCSV(&output, address, address); err != nil {
			t.Fatal(err)
		}
		const expectedLines = 2
		if bytes.Count(output.Bytes(), []byte{'\n'}) != expectedLines {
			t.Fatalf("дамп одного адреса: %q", output.String())
		}
	}
}

// TestDumpErrors проверяет диапазоны и ошибки при заполнении и сбросе буфера CSV.
func TestDumpErrors(t *testing.T) {
	memory := &vm.Memory{}
	for _, bounds := range [][2]uint32{{2, 1}, {0, assembler.MaxAddress + 1}, {0, vm.MaxDumpCells}} {
		var output bytes.Buffer
		if err := memory.DumpCSV(&output, bounds[0], bounds[1]); err == nil || output.Len() != 0 {
			t.Fatalf("принят диапазон %v: %v", bounds, err)
		}
	}
	for _, end := range []uint32{0, 2000} {
		if err := memory.DumpCSV(brokenWriter{}, 0, end); err == nil {
			t.Fatal("ошибка записи CSV потеряна")
		}
	}
	if err := vm.ValidateRange(0, vm.MaxDumpCells-1); err != nil {
		t.Fatalf("граница лимита дампа отклонена: %v", err)
	}
}
