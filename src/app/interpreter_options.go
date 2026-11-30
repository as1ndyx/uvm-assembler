package app

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"uvmassembler/src/assembler"
	"uvmassembler/src/vm"
)

// interpreterOptions содержит пути двоичного файла и CSV и включительные границы дампа.
type interpreterOptions struct {
	input  string
	output string
	start  int64
	end    int64
}

// parseInterpreterFlags разбирает параметры отдельного CLI интерпретатора.
// Значение -1 отличает отсутствующую границу от допустимого адреса 0.
func parseInterpreterFlags(args []string, writer io.Writer) (interpreterOptions, error) {
	var opts interpreterOptions
	flags := flag.NewFlagSet("interpreter", flag.ContinueOnError)
	flags.SetOutput(writer)
	flags.StringVar(&opts.input, "input", "", "путь к двоичному файлу (обязательно)")
	flags.StringVar(&opts.output, "output", "", "путь к дампу CSV (обязательно)")
	flags.Int64Var(&opts.start, "start", -1, "первый адрес дампа, включительно (обязательно)")
	flags.Int64Var(&opts.end, "end", -1, "последний адрес дампа, включительно (обязательно)")
	if err := flags.Parse(args); err != nil {
		return interpreterOptions{}, err
	}
	if flags.NArg() != 0 {
		return interpreterOptions{}, fmt.Errorf("лишние позиционные аргументы: %s", strings.Join(flags.Args(), " "))
	}
	return opts, validateInterpreterOptions(opts)
}

// validateInterpreterOptions проверяет пути и диапазон до преобразования адресов к uint32.
func validateInterpreterOptions(opts interpreterOptions) error {
	if strings.TrimSpace(opts.input) == "" || strings.TrimSpace(opts.output) == "" {
		return fmt.Errorf("укажите оба параметра: -input <файл> -output <файл>")
	}
	if opts.start < 0 || opts.end < 0 {
		return fmt.Errorf("укажите неотрицательные границы -start и -end")
	}
	if opts.start > int64(assembler.MaxAddress) || opts.end > int64(assembler.MaxAddress) {
		return fmt.Errorf("границы дампа не могут превышать %d", assembler.MaxAddress)
	}
	return vm.ValidateRange(uint32(opts.start), uint32(opts.end))
}
