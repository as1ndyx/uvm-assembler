package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// saveBinary сохраняет машинный код через общий механизм безопасной записи результата.
func saveBinary(opts options, data []byte) error {
	return saveResult(opts, func(writer io.Writer) error {
		_, err := writer.Write(data)
		return err
	})
}

// saveResult заменяет результат только после успешной записи и закрытия временного файла.
// Обратный вызов позволяет записывать и машинный код, и потоковый CSV без дублирования.
func saveResult(opts options, write func(io.Writer) error) error {
	if err := validateOutput(opts); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(opts.output), ".assembler-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	writeErr := write(file)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), opts.output)
}

// validateOutput запрещает перезапись исходника, каталогов и символических ссылок.
// os.SameFile выявляет также жёсткую ссылку на исходный файл.
func validateOutput(opts options) error {
	output, err := os.Lstat(opts.output)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !output.Mode().IsRegular() {
		return fmt.Errorf("выходной путь должен указывать на обычный файл")
	}
	input, err := os.Stat(opts.input)
	if err != nil {
		return err
	}
	if os.SameFile(input, output) {
		return fmt.Errorf("исходный и выходной файлы совпадают")
	}
	return nil
}
