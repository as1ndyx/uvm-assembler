package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"uvmassembler/src/vm"
)

// RunInterpreter запускает интерпретатор и возвращает код завершения без вызова os.Exit.
// Дамп записывается только после успешного выполнения всей двоичной программы.
func RunInterpreter(args []string, stdout, stderr io.Writer) int {
	opts, err := parseInterpreterFlags(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return exitSuccess
	}
	if err == nil {
		err = interpret(opts, stdout)
	}
	if err != nil {
		fmt.Fprintln(stderr, "ошибка:", err)
		return exitError
	}
	return exitSuccess
}

// interpret читает код, исполняет его с чистой памятью и сохраняет выбранный диапазон в CSV.
func interpret(opts interpreterOptions, stdout io.Writer) error {
	code, err := os.ReadFile(opts.input)
	if err != nil {
		return fmt.Errorf("чтение двоичного файла: %w", err)
	}
	memory, err := vm.Execute(code)
	if err != nil {
		return err
	}
	paths := options{input: opts.input, output: opts.output}
	if err := saveResult(paths, func(writer io.Writer) error {
		return memory.DumpCSV(writer, uint32(opts.start), uint32(opts.end))
	}); err != nil {
		return fmt.Errorf("сохранение CSV: %w", err)
	}
	_, err = fmt.Fprintf(stdout, "Дамп памяти %d…%d сохранён: %s\n", opts.start, opts.end, opts.output)
	return err
}
