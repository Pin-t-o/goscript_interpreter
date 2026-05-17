package evaluator

import (
	"bytes"
	"testing"

	"goscript/lexer"
	"goscript/object"
	"goscript/parser"
)

func testEval(t *testing.T, input string) (object.Object, string) {
	t.Helper()
	l := lexer.New(input)
	p := parser.New(l)
	program := p.ParseProgram()
	if len(p.Errors) > 0 {
		t.Fatalf("errores del parser: %v", p.Errors)
	}
	env := object.NewEnvironment()
	var out bytes.Buffer
	result := Eval(program, env, &out)
	return result, out.String()
}

func testIntegerObject(t *testing.T, obj object.Object, expected int64) {
	t.Helper()
	result, ok := obj.(*object.Integer)
	if !ok {
		t.Fatalf("obj no es Integer. obtenido=%T (%v)", obj, obj)
	}
	if result.Value != expected {
		t.Fatalf("valor incorrecto. esperado=%d, obtenido=%d", expected, result.Value)
	}
}

func testBooleanObject(t *testing.T, obj object.Object, expected bool) {
	t.Helper()
	result, ok := obj.(*object.Boolean)
	if !ok {
		t.Fatalf("obj no es Boolean. obtenido=%T (%v)", obj, obj)
	}
	if result.Value != expected {
		t.Fatalf("valor booleano incorrecto. esperado=%t, obtenido=%t", expected, result.Value)
	}
}

// Equivalent to the professor-style evaluator groups:
// Literales, aritmética, strings, comparaciones, variables, condicionales,
// while, for, funciones, recursión, closures y errores de ejecución.
func TestEvalIntegerExpressions(t *testing.T) {
	tests := map[string]int64{
		"5;":                         5,
		"10;":                        10,
		"-5;":                        -5,
		"5 + 5 + 5 + 5 - 10;":        10,
		"2 * 2 * 2 * 2 * 2;":         32,
		"50 / 2 * 2 + 10;":           60, // / returns float, but final not integer -> omitted below
		"5 * (2 + 10);":              60,
		"2 ^ 8;":                     256,
		"10 % 3;":                    1,
		"(5 + 10 * 2 + 15 / 3) * 2;": 0,
	}
	delete(tests, "50 / 2 * 2 + 10;")
	delete(tests, "(5 + 10 * 2 + 15 / 3) * 2;")
	for input, expected := range tests {
		evaluated, _ := testEval(t, input)
		testIntegerObject(t, evaluated, expected)
	}
}

func TestEvalFloatExpressions(t *testing.T) {
	tests := map[string]string{
		"10 / 4;":           "2.5",
		"3.0 + 2;":          "5",
		"(5 + 10 * 2) / 5;": "5",
		"2.5 * 4;":          "10",
	}
	for input, expected := range tests {
		evaluated, _ := testEval(t, input)
		if evaluated.Inspect() != expected {
			t.Fatalf("float incorrecto para %q. esperado=%q, obtenido=%q", input, expected, evaluated.Inspect())
		}
	}
}

func TestEvalBooleanExpressions(t *testing.T) {
	tests := map[string]bool{
		"true;":               true,
		"false;":              false,
		"1 < 2;":              true,
		"1 > 2;":              false,
		"1 == 1;":             true,
		"1 != 2;":             true,
		"true == false;":      false,
		"true && !false;":     true,
		"false || true;":      true,
		"(1 < 2) && (2 < 3);": true,
	}
	for input, expected := range tests {
		evaluated, _ := testEval(t, input)
		testBooleanObject(t, evaluated, expected)
	}
}

func TestStringConcatenation(t *testing.T) {
	evaluated, _ := testEval(t, `"Hola, " + "mundo" + "!";`)
	str, ok := evaluated.(*object.String)
	if !ok || str.Value != "Hola, mundo!" {
		t.Fatalf("string inesperado: %#v", evaluated)
	}
}

func TestIfElseExpressions(t *testing.T) {
	tests := map[string]int64{
		"if (true) { 10; }":                          10,
		"if (false) { 10; } else { 20; }":            20,
		"if (1 > 2) { 10; } else if (2 > 1) { 30; }": 30,
	}
	for input, expected := range tests {
		evaluated, _ := testEval(t, input)
		testIntegerObject(t, evaluated, expected)
	}
}

func TestWhileForBreakContinueAndPrint(t *testing.T) {
	input := `
var suma = 0;
for (var i = 1; i <= 5; i = i + 1) {
    if (i == 3) { continue; }
    suma = suma + i;
}
print(suma);
var n = 0;
while (true) {
    n = n + 1;
    if (n == 3) { break; }
}
print(n);
`
	_, out := testEval(t, input)
	if out != "12\n3\n" {
		t.Fatalf("salida inesperada: %q", out)
	}
}

func TestFunctionApplication(t *testing.T) {
	tests := map[string]int64{
		"var identity = func(x) { return x; }; identity(5);": 5,
		"var double = func(x) { return x * 2; }; double(5);": 10,
		"var add = func(x, y) { return x + y; }; add(5, 5);": 10,
		"func(x) { return x; }(5);":                          5,
	}
	for input, expected := range tests {
		evaluated, _ := testEval(t, input)
		testIntegerObject(t, evaluated, expected)
	}
}

func TestRecursion(t *testing.T) {
	input := `
var factorial = func(n) {
    if (n == 0) { return 1; }
    return n * factorial(n - 1);
};
factorial(5);
`
	evaluated, _ := testEval(t, input)
	testIntegerObject(t, evaluated, 120)
}

func TestClosures(t *testing.T) {
	input := `
var newAdder = func(x) {
    return func(y) { return x + y; };
};
var addTwo = newAdder(2);
addTwo(3);
`
	evaluated, _ := testEval(t, input)
	testIntegerObject(t, evaluated, 5)
}

func TestProfessorCompatibilityProgram(t *testing.T) {
	input := `
let total = 0;
for (let i = 1; i <= 4; let i = i + 1) {
    let total = total + i;
}
print(total);
let f = function(n) {
    if (n == 0) { return 1; }
    return n * f(n - 1);
};
print(f(4));
`
	_, out := testEval(t, input)
	if out != "10\n24\n" {
		t.Fatalf("compatibilidad inesperada: %q", out)
	}
}

func TestRuntimeErrors(t *testing.T) {
	tests := []string{
		"5 + true;",
		"5 / 0;",
		"foobar;",
		"var f = func(a) { return a; }; f(1, 2);",
		"break;",
	}
	for _, input := range tests {
		evaluated, _ := testEval(t, input)
		if evaluated.Type() != object.ERROR_OBJ {
			t.Fatalf("se esperaba ERROR para %q, obtenido=%s", input, evaluated.Type())
		}
	}
}
