package main

import (
	"fmt"
	"os"

	"goscript/evaluator"
	"goscript/lexer"
	"goscript/object"
	"goscript/parser"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "uso: go run . <archivo_fuente>")
		fmt.Fprintln(os.Stderr, "ejemplo: go run . examples/demo.gox")
		os.Exit(1)
	}

	if err := runFile(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runFile(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("no se pudo leer el archivo %q: %w", path, err)
	}

	l := lexer.New(string(content))
	p := parser.New(l)
	program := p.ParseProgram()
	if len(p.Errors) > 0 {
		fmt.Fprintln(os.Stderr, "errores detectados durante el análisis:")
		for _, msg := range p.Errors {
			fmt.Fprintln(os.Stderr, " -", msg)
		}
		return fmt.Errorf("la ejecución se detuvo por errores léxicos o sintácticos")
	}

	env := object.NewEnvironment()
	result := evaluator.Eval(program, env, os.Stdout)
	if errObj, ok := result.(*object.Error); ok {
		return fmt.Errorf("error de ejecución: %s", errObj.Message)
	}
	return nil
}
