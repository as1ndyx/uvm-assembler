// Package app предоставляет интерфейс командной строки ассемблера.
package app

import (
	"flag"
	"fmt"
	"io"
	"strings"
)

// options хранит пути файлов и признак вывода промежуточного представления.
type options struct {
	input    string
	output   string
	testMode bool
}

// parseFlags принимает обязательные пути и необязательный тестовый режим.
// На первом этапе путь output сохраняется, но файл ещё не создаётся.
func parseFlags(args []string, writer io.Writer) (options, error) {
	var opts options
	flags := flag.NewFlagSet("assembler", flag.ContinueOnError)
	flags.SetOutput(writer)
	flags.StringVar(&opts.input, "input", "", "путь к исходному файлу программы (обязательно)")
	flags.StringVar(&opts.output, "output", "", "путь к будущему двоичному файлу (обязательно)")
	flags.BoolVar(&opts.testMode, "test", false, "вывести поля A, B, C, D; этап 1")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	if flags.NArg() != 0 {
		return options{}, fmt.Errorf("лишние позиционные аргументы: %s", strings.Join(flags.Args(), " "))
	}
	if strings.TrimSpace(opts.input) == "" || strings.TrimSpace(opts.output) == "" {
		return options{}, fmt.Errorf("укажите оба параметра: -input <файл> -output <файл>")
	}
	return opts, nil
}
