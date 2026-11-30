package app

import (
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

// Run запускает первый этап; ошибки направляются в stderr, результат — в stdout.
// В тестовом режиме stdout содержит только поля команд без служебных сообщений.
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

// assemble читает исходный файл и строит промежуточное представление.
// Машинный код и запись output относятся ко второму этапу.
func assemble(opts options, stdout io.Writer) error {
	file, err := os.Open(opts.input)
	if err != nil {
		return fmt.Errorf("открытие исходного файла: %w", err)
	}
	defer file.Close()
	program, err := assembler.Parse(file)
	if err != nil {
		return err
	}
	if opts.testMode {
		return assembler.Print(stdout, program)
	}
	_, err = fmt.Fprintf(stdout,
		"Этап 1: разобрано команд: %d.\nДвоичный файл %q будет формироваться на этапе 2.\n",
		len(program), opts.output)
	return err
}
