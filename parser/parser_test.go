package parser

import (
	"testing"

	"goscript/ast"
	"goscript/lexer"
)

func checkParserErrors(t *testing.T, p *Parser) {
	t.Helper()
	if len(p.Errors) == 0 {
		return
	}
	t.Fatalf("parser tiene errores: %v", p.Errors)
}

// Equivalent to the professor-style parser test groups:
// Declaraciones, expresiones prefijas/infijas, condicionales, bucles, funciones y errores.
func TestVarAndLetStatements(t *testing.T) {
	input := `var x = 5; let y = 10; var z = x + y;`
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 3 {
		t.Fatalf("se esperaban 3 statements, obtenido=%d", len(program.Statements))
	}
	for _, expected := range []string{"x", "y", "z"} {
		stmt, ok := program.Statements[0].(*ast.VarStatement)
		_ = stmt
		_ = ok
		_ = expected
		break
	}
	first := program.Statements[0].(*ast.VarStatement)
	second := program.Statements[1].(*ast.VarStatement)
	if first.Name.Value != "x" || second.Name.Value != "y" {
		t.Fatalf("nombres de variables inesperados: %s, %s", first.Name.Value, second.Name.Value)
	}
	if second.RebindOuter != true {
		t.Fatalf("let debe activar RebindOuter")
	}
}

func TestReturnStatements(t *testing.T) {
	input := `return 5; return x; return x + y;`
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)
	if len(program.Statements) != 3 {
		t.Fatalf("se esperaban 3 returns, obtenido=%d", len(program.Statements))
	}
	for i, stmt := range program.Statements {
		if _, ok := stmt.(*ast.ReturnStatement); !ok {
			t.Fatalf("statement %d no es ReturnStatement", i)
		}
	}
}

func TestOperatorPrecedenceParsing(t *testing.T) {
	tests := map[string]string{
		"-a * b;":                "((-a) * b);",
		"a + b * c + d / e - f;": "(((a + (b * c)) + (d / e)) - f);",
		"3 + 4; -5 * 5;":         "(3 + 4);((-5) * 5);",
		"5 > 4 == 3 < 4;":        "((5 > 4) == (3 < 4));",
		"true == false || true;": "((true == false) || true);",
		"1 + (2 + 3) + 4;":       "((1 + (2 + 3)) + 4);",
		"a + add(b * c) + d;":    "((a + add((b * c))) + d);",
		"2 ^ 3 ^ 2;":             "(2 ^ (3 ^ 2));",
	}
	for input, expected := range tests {
		l := lexer.New(input)
		p := New(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)
		if actual := program.String(); actual != expected {
			t.Fatalf("precedencia incorrecta para %q. esperado=%q, obtenido=%q", input, expected, actual)
		}
	}
}

func TestIfElseIfElseExpression(t *testing.T) {
	input := `if (x < y) { x; } else if (x == y) { y; } else { 0; }`
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)
	stmt := program.Statements[0].(*ast.ExpressionStatement)
	exp, ok := stmt.Expression.(*ast.IfExpression)
	if !ok {
		t.Fatalf("la expresión no es IfExpression")
	}
	if len(exp.Branches) != 2 || exp.Alternative == nil {
		t.Fatalf("ramas de if inesperadas: %+v", exp)
	}
}

func TestWhileAndForStatements(t *testing.T) {
	input := `while (i < 3) { i = i + 1; } for (var j = 0; j < 3; j = j + 1) { print(j); }`
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)
	if _, ok := program.Statements[0].(*ast.WhileStatement); !ok {
		t.Fatalf("primer statement no es WhileStatement")
	}
	if _, ok := program.Statements[1].(*ast.ForStatement); !ok {
		t.Fatalf("segundo statement no es ForStatement")
	}
}

func TestFunctionLiteralAndCall(t *testing.T) {
	input := `var suma = func(a, b) { return a + b; }; suma(1, 2);`
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)
	stmt := program.Statements[0].(*ast.VarStatement)
	fn, ok := stmt.Value.(*ast.FunctionLiteral)
	if !ok {
		t.Fatalf("se esperaba FunctionLiteral")
	}
	if len(fn.Parameters) != 2 {
		t.Fatalf("se esperaban 2 parámetros")
	}
	callStmt := program.Statements[1].(*ast.ExpressionStatement)
	if _, ok := callStmt.Expression.(*ast.CallExpression); !ok {
		t.Fatalf("se esperaba CallExpression")
	}
}

func TestParserCollectsErrors(t *testing.T) {
	input := `var = 10; if (true { print("x"); }`
	l := lexer.New(input)
	p := New(l)
	_ = p.ParseProgram()
	if len(p.Errors) == 0 {
		t.Fatalf("se esperaban errores sintácticos")
	}
}
