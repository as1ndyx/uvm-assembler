// Команда assembler переводит программу УВМ в промежуточное представление.
package main

import (
	"os"

	"uvmassembler/src/app"
)

// main передаёт аргументы приложению и возвращает его код завершения.
func main() {
	os.Exit(app.Run(os.Args[1:], os.Stdout, os.Stderr))
}
