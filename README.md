# GoScript Interpreter

Intérprete educativo en Go con arquitectura modular:

- `token/`: tipos de token y palabras reservadas.
- `lexer/`: análisis léxico.
- `ast/`: árbol sintáctico abstracto.
- `parser/`: Pratt Parser.
- `object/`: sistema de objetos y entornos.
- `evaluator/`: evaluador tree-walking.
- `main.go`: lectura de archivo y ejecución.
- `examples/`: programas de ejemplo.

## Ejecutar

```bash
go run . examples/demo.gox
```

También se incluye un archivo compatible con el ejemplo del profesor:

```bash
go run . examples/ejemplo_profesor.lf
```

## Ejecutar pruebas

```bash
go test ./...
```

## Sintaxis principal

```go
var x = 10;
var suma = func(a, b) {
    return a + b;
};

if (x > 5) {
    print(suma(x, 2));
} else {
    print(0);
}
```

## Compatibilidad con el ejemplo de clase

También acepta:

- `let` además de `var`
- `function` además de `func`
- `elseif` además de `else if`
- `and` / `or` además de `&&` / `||`
