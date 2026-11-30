// Команда interpreter выполняет двоичную программу УВМ и сохраняет дамп памяти в CSV.
package main

import (
	"os"

	"uvmassembler/src/app"
)

// main передаёт аргументы интерпретатору и возвращает его код завершения.
func main() {
	os.Exit(app.RunInterpreter(os.Args[1:], os.Stdout, os.Stderr))
}
