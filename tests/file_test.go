package tests

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"uvmassembler/src/app"
)

// TestInvalidSourcePreservesOutput проверяет, что ошибка поздней строки не портит результат.
func TestInvalidSourcePreservesOutput(t *testing.T) {
	directory := t.TempDir()
	input := filepath.Join(directory, "source.asm")
	output := filepath.Join(directory, "output.bin")
	writeFixture(t, input, "mem[0]=1\nmem[1]=32768\n")
	writeFixture(t, output, "старый результат")
	checkFileFailure(t, input, output)
	checkContent(t, output, []byte("старый результат"))
}

// TestOutputPathErrors проверяет каталог, отсутствующего родителя и родителя-файл.
func TestOutputPathErrors(t *testing.T) {
	directory := t.TempDir()
	input := filepath.Join(directory, "source.asm")
	writeFixture(t, input, "mem[0]=1")
	for _, output := range []string{directory, filepath.Join(directory, "missing", "out"), input + "/out"} {
		checkFileFailure(t, input, output)
	}
	checkContent(t, input, []byte("mem[0]=1"))
}

// TestSourceAliases защищает исходник при одинаковом пути, жёсткой и символической ссылке.
func TestSourceAliases(t *testing.T) {
	directory := t.TempDir()
	input := filepath.Join(directory, "source.asm")
	writeFixture(t, input, "mem[0]=1")
	checkFileFailure(t, input, input)
	for name, link := range map[string]func(string, string) error{"hard": os.Link, "symbolic": os.Symlink} {
		output := filepath.Join(directory, name)
		if err := link(input, output); err != nil {
			t.Fatal(err)
		}
		checkFileFailure(t, input, output)
	}
	checkContent(t, input, []byte("mem[0]=1"))
}

// TestSymbolicInputAlias защищает исходник и при указании символической ссылки через -input.
func TestSymbolicInputAlias(t *testing.T) {
	directory := t.TempDir()
	input := filepath.Join(directory, "source.asm")
	alias := filepath.Join(directory, "alias.asm")
	writeFixture(t, input, "mem[0]=1")
	if err := os.Symlink(input, alias); err != nil {
		t.Fatal(err)
	}
	checkFileFailure(t, alias, input)
	checkContent(t, input, []byte("mem[0]=1"))
}

// TestDanglingOutputLink не допускает запись по символической ссылке на отсутствующий файл.
func TestDanglingOutputLink(t *testing.T) {
	directory := t.TempDir()
	output := filepath.Join(directory, "link.bin")
	target := filepath.Join(directory, "missing.bin")
	if err := os.Symlink(target, output); err != nil {
		t.Fatal(err)
	}
	checkFileFailure(t, "../examples/stage2/spec.asm", output)
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("неожиданное создание цели ссылки: %v", err)
	}
}

// checkFileFailure проверяет код ошибки и отсутствие сообщения об успешной записи.
func checkFileFailure(t *testing.T, input, output string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := app.Run([]string{"-input", input, "-output", output, "-test"}, &stdout, &stderr)
	if code != wantError || stdout.Len() != 0 || stderr.Len() == 0 {
		t.Fatalf("код=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

// writeFixture записывает небольшой исходник или предыдущий результат для файловых тестов.
func writeFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

// checkContent сравнивает файл с ожидаемыми байтами без повторного использования кодировщика.
func checkContent(t *testing.T, path string, expected []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, expected) {
		t.Fatalf("файл %s: %X, %v; ожидалось %X", path, got, err, expected)
	}
}
