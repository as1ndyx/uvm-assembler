// Package tests проверяет ассемблер и CLI варианта №22 независимо от реализации.
package tests

import (
	"bytes"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"

	"uvmassembler/src/assembler"
)

// TestSpecification сравнивает четыре команды с полями из задания и текстовым эталоном.
func TestSpecification(t *testing.T) {
	source, err := os.ReadFile("../examples/stage1/spec.asm")
	if err != nil {
		t.Fatal(err)
	}
	got, err := assembler.Parse(bytes.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	want := []assembler.Instruction{
		{A: 23, B: 945, C: 986}, {A: 3, B: 710, C: 527},
		{A: 0, B: 728, C: 539, D: 216}, {A: 2, B: 142, C: 69, D: 972},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("получено %+v, ожидалось %+v", got, want)
	}
	var output bytes.Buffer
	if err := assembler.Print(&output, got); err != nil {
		t.Fatal(err)
	}
	expected, err := os.ReadFile("../examples/stage1/spec.expected")
	if err != nil {
		t.Fatal(err)
	}
	if output.String() != string(expected) {
		t.Fatalf("неверный вывод: %s", output.String())
	}
}

// TestSyntaxFeatures проверяет BOM, CRLF, пробелы, комментарии и десятичные ведущие нули.
func TestSyntaxFeatures(t *testing.T) {
	source := "\uFEFF# Начало\r\n; комментарий\r\n\tmem [ 008 ] = 009 # значение\r\n" +
		"mem [ mem [ 1 ] + 0 ] = mem [ 2 ]; запись\nmem[mem[3]]=mem[4]%mem[5]"
	got, err := assembler.Parse(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	want := []assembler.Instruction{
		{A: 23, B: 9, C: 8}, {A: 0, B: 2, C: 1, D: 0}, {A: 2, B: 5, C: 3, D: 4},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("получено %+v, ожидалось %+v", got, want)
	}
	if got[1].String() != "A=0, B=2, C=1, D=0" {
		t.Fatal("нулевое поле D потеряно")
	}
}

// TestFieldBoundaries допускает нули и максимумы всех полей без выделения памяти УВМ.
func TestFieldBoundaries(t *testing.T) {
	cases := []string{
		"mem[0]=0", "mem[268435455]=32767", "mem[268435455]=mem[268435455]",
		"mem[mem[268435455]+511]=mem[268435455]",
		"mem[mem[268435455]]=mem[268435455]%mem[268435455]",
		"mem[mem[0]+0]=mem[0]", "mem[mem[0]]=mem[0]%mem[0]",
	}
	for _, source := range cases {
		t.Run(source, func(t *testing.T) {
			if _, err := assembler.Parse(strings.NewReader(source)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestOverflow отклоняет переполнение каждого поля и числа, не помещающиеся в uint64.
func TestOverflow(t *testing.T) {
	cases := map[string]string{
		"mem[0]=32768": "B", "mem[268435456]=0": "C",
		"mem[0]=mem[268435456]": "B", "mem[268435456]=mem[0]": "C",
		"mem[mem[0]+0]=mem[268435456]": "B", "mem[mem[268435456]+0]=mem[0]": "C",
		"mem[mem[0]+512]=mem[0]": "D", "mem[mem[0]]=mem[0]%mem[268435456]": "B",
		"mem[mem[268435456]]=mem[0]%mem[0]": "C", "mem[mem[0]]=mem[268435456]%mem[0]": "D",
		"mem[0]=99999999999999999999999999999999": "B",
	}
	for source, field := range cases {
		t.Run(source, func(t *testing.T) {
			_, err := assembler.Parse(strings.NewReader(source))
			if err == nil || !strings.Contains(err.Error(), "поле "+field) {
				t.Fatalf("ожидалась ошибка поля %s, получено %v", field, err)
			}
		})
	}
}

// TestInvalidSyntax проверяет неверные команды, номера строк и отсутствие частичного результата.
func TestInvalidSyntax(t *testing.T) {
	cases := []string{
		"MEM[0]=1", "mem[-1]=0", "mem[0]=-1", "mem[0]=1.5", "mem[0]=0x10",
		"mem[0]=mem[1]+mem[2]", "mem[mem[1]]=mem[2]", "load 1, 2", "mem[0]=1 garbage",
		"mem[0]=1 mem[1]=2", "mem[0]=", "mem[0]==1", "mem[0]=1\x00", "\xff",
	}
	for _, source := range cases {
		t.Run(source, func(t *testing.T) {
			got, err := assembler.Parse(strings.NewReader("mem[0]=1\n\n" + source))
			if err == nil || !strings.Contains(err.Error(), "строка 3") {
				t.Fatalf("ожидалась ошибка строки 3, получено %v", err)
			}
			if got != nil {
				t.Fatal("при ошибке возвращена частичная программа")
			}
		})
	}
}

// TestInputErrors проверяет пустой ввод, слишком длинную строку и ошибку устройства чтения.
func TestInputErrors(t *testing.T) {
	cases := []string{"", "\n# комментарий\n; ещё один", strings.Repeat("1", assembler.MaxLineBytes)}
	for _, source := range cases {
		if _, err := assembler.Parse(strings.NewReader(source)); err == nil {
			t.Fatal("ожидалась ошибка входных данных")
		}
	}
	reader := io.MultiReader(strings.NewReader("mem[0]=1\n"), brokenReader{})
	if got, err := assembler.Parse(reader); err == nil || got != nil {
		t.Fatalf("ожидалась ошибка чтения без частичного результата: %+v, %v", got, err)
	}
}

// brokenReader имитирует ошибку устройства чтения.
type brokenReader struct{}

// Read возвращает ошибку, не выдавая данные.
func (brokenReader) Read([]byte) (int, error) {
	return 0, errors.New("ошибка чтения")
}

// brokenWriter имитирует закрытый канал вывода.
type brokenWriter struct{}

// Write возвращает ошибку, не принимая данные.
func (brokenWriter) Write([]byte) (int, error) {
	return 0, errors.New("ошибка записи")
}

// TestPrintError проверяет передачу ошибки вывода вызывающему коду.
func TestPrintError(t *testing.T) {
	if err := assembler.Print(brokenWriter{}, []assembler.Instruction{{A: 23}}); err == nil {
		t.Fatal("ошибка вывода потеряна")
	}
}
