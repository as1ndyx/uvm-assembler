package tests

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"uvmassembler/src/app"
)

// Ожидаемые коды завершения взяты из контракта CLI, а не из реализации.
const (
	wantSuccess = 0
	wantError   = 1
)

// TestCLIOutput проверяет оба режима и замену старого файла точным машинным кодом.
func TestCLIOutput(t *testing.T) {
	for _, testMode := range []bool{false, true} {
		outputPath := filepath.Join(t.TempDir(), "program.bin")
		const original = "существующий файл"
		if err := os.WriteFile(outputPath, []byte(original), 0600); err != nil {
			t.Fatal(err)
		}
		args := []string{"-input", "../examples/stage1/spec.asm", "-output", outputPath}
		if testMode {
			args = append(args, "-test")
		}
		var stdout, stderr bytes.Buffer
		if code := app.Run(args, &stdout, &stderr); code != wantSuccess {
			t.Fatalf("код %d: %s", code, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("неожиданный stderr: %s", stderr.String())
		}
		checkModeOutput(t, stdout.String(), testMode)
		content, err := os.ReadFile(outputPath)
		if err != nil || !bytes.Equal(content, bytes.Join(specMachineBytes(), nil)) {
			t.Fatalf("неверное содержимое output: %X, %v", content, err)
		}
	}
}

// checkModeOutput сверяет результат CLI с эталоном или сообщением обычного режима.
func checkModeOutput(t *testing.T, output string, testMode bool) {
	t.Helper()
	if !testMode {
		if output != "Размер двоичного файла: 35 байт\n" {
			t.Fatalf("неверный обычный вывод: %s", output)
		}
		return
	}
	want, err := os.ReadFile("../examples/stage2/spec.expected")
	if err != nil {
		t.Fatal(err)
	}
	if output != string(want) {
		t.Fatalf("неверный тестовый вывод: %s", output)
	}
}

// TestCLIErrors проверяет параметры, доступность исходника и отсутствие частичного stdout.
func TestCLIErrors(t *testing.T) {
	base := []string{"-input", "../examples/stage1/spec.asm", "-output", "unused.bin"}
	cases := [][]string{
		nil, {"-input", "file"}, {"-output", "file"}, {"-unknown"}, {"-input"},
		{"-input", " ", "-output", "file"}, {"-input", "missing.asm", "-output", "file"},
		{"-input", t.TempDir(), "-output", "file"},
		{"-input", "../examples/stage1/invalid.asm", "-output", "file", "-test"},
		append(append([]string{}, base...), "extra"),
		append(append([]string{}, base...), "-test=maybe"),
	}
	for _, args := range cases {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := app.Run(args, &stdout, &stderr); code != wantError {
				t.Fatalf("ожидался код 1, получено %d", code)
			}
			if stdout.Len() != 0 || stderr.Len() == 0 {
				t.Fatalf("stdout=%q, stderr=%q", stdout.String(), stderr.String())
			}
		})
	}
}

// TestCLIHelp проверяет успешный вывод справки без обязательных параметров.
func TestCLIHelp(t *testing.T) {
	for _, flag := range []string{"-h", "-help"} {
		var stdout, stderr bytes.Buffer
		if code := app.Run([]string{flag}, &stdout, &stderr); code != wantSuccess {
			t.Fatalf("справка завершилась с кодом %d", code)
		}
		if !strings.Contains(stderr.String(), "-input") || stdout.Len() != 0 {
			t.Fatal("неверный вывод справки")
		}
	}
}

// TestCLIWriteErrors проверяет ошибки stdout в обоих режимах.
func TestCLIWriteErrors(t *testing.T) {
	for _, mode := range []string{"-test=true", "-test=false"} {
		outputPath := filepath.Join(t.TempDir(), "program.bin")
		args := []string{"-input", "../examples/stage1/spec.asm", "-output", outputPath, mode}
		var stderr bytes.Buffer
		if code := app.Run(args, brokenWriter{}, &stderr); code != wantError {
			t.Fatalf("ошибка записи не отражена в коде завершения: %d", code)
		}
	}
}

// TestCLICreatesBinary проверяет создание файла по пути с пробелами.
func TestCLICreatesBinary(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "machine code.bin")
	args := []string{"-input", "../examples/stage2/spec.asm", "-output", outputPath, "-test"}
	var stdout, stderr bytes.Buffer
	if code := app.Run(args, &stdout, &stderr); code != wantSuccess {
		t.Fatalf("код %d: %s", code, stderr.String())
	}
	data, err := os.ReadFile(outputPath)
	if err != nil || !bytes.Equal(data, bytes.Join(specMachineBytes(), nil)) {
		t.Fatalf("неверный двоичный файл: %X, %v", data, err)
	}
}
