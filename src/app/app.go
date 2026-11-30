package app

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"uvmassembler/src/assembler"
)

// Коды завершения отделяют успешный запуск и справку от ошибки.
const (
	exitSuccess = 0
	exitError   = 1
)

// Run запускает ассемблер; ошибки направляются в stderr, результат — в stdout.
// Этап 2: файл записывается в обоих режимах, тестовый режим также показывает байты.
func Run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseFlags(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return exitSuccess
	}
	if err == nil {
		err = assemble(opts, stdout)
	}
	if err != nil {
		fmt.Fprintln(stderr, "ошибка:", err)
		return exitError
	}
	return exitSuccess
}

// assemble разбирает всю программу, кодирует её и только затем записывает результат.
func assemble(opts options, stdout io.Writer) error {
	program, err := loadProgram(opts.input)
	if err != nil {
		return err
	}
	commands, err := assembler.Encode(program)
	if err != nil {
		return err
	}
	data := bytes.Join(commands, nil)
	if err := saveBinary(opts, data); err != nil {
		return fmt.Errorf("запись двоичного файла: %w", err)
	}
	if opts.testMode {
		if err := assembler.PrintBytes(stdout, commands); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(stdout, "Размер двоичного файла: %d байт\n", len(data))
	return err
}

// loadProgram открывает исходник, разбирает команды и закрывает файл до записи результата.
func loadProgram(path string) ([]assembler.Instruction, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("открытие исходного файла: %w", err)
	}
	defer file.Close()
	return assembler.Parse(file)
}
