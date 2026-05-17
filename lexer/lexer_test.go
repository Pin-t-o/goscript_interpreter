package lexer

import (
	"testing"

	"goscript/token"
)

// Equivalent to the professor-style lexer test groups:
// Operadores, Literales, Keywords, Identificadores, Delimitadores, Comentarios.
func TestNextTokenCompleteSequence(t *testing.T) {
	input := `
var five = 5;
let ten = 10;
var decimal = 3.14;
var text = "hola";
func(x, y) { return x + y; }
if (five <= ten && five != 0) { print(text); } else if (five >= ten || false) { break; }
while (true) { continue; }
for (var i = 0; i < 3; i = i + 1) { print(i); }
// comentario ignorado
null == null;
2 ^ 8;
10 % 3;
!true;
`

	tests := []struct {
		expectedType    token.TokenType
		expectedLiteral string
	}{
		{token.VAR, "var"}, {token.IDENT, "five"}, {token.ASSIGN, "="}, {token.INT, "5"}, {token.SEMICOLON, ";"},
		{token.LET, "let"}, {token.IDENT, "ten"}, {token.ASSIGN, "="}, {token.INT, "10"}, {token.SEMICOLON, ";"},
		{token.VAR, "var"}, {token.IDENT, "decimal"}, {token.ASSIGN, "="}, {token.FLOAT, "3.14"}, {token.SEMICOLON, ";"},
		{token.VAR, "var"}, {token.IDENT, "text"}, {token.ASSIGN, "="}, {token.STRING, "hola"}, {token.SEMICOLON, ";"},
		{token.FUNC, "func"}, {token.LPAREN, "("}, {token.IDENT, "x"}, {token.COMMA, ","}, {token.IDENT, "y"}, {token.RPAREN, ")"}, {token.LBRACE, "{"},
		{token.RETURN, "return"}, {token.IDENT, "x"}, {token.PLUS, "+"}, {token.IDENT, "y"}, {token.SEMICOLON, ";"}, {token.RBRACE, "}"},
		{token.IF, "if"}, {token.LPAREN, "("}, {token.IDENT, "five"}, {token.LTE, "<="}, {token.IDENT, "ten"}, {token.AND, "&&"}, {token.IDENT, "five"}, {token.NOT_EQ, "!="}, {token.INT, "0"}, {token.RPAREN, ")"},
		{token.LBRACE, "{"}, {token.PRINT, "print"}, {token.LPAREN, "("}, {token.IDENT, "text"}, {token.RPAREN, ")"}, {token.SEMICOLON, ";"}, {token.RBRACE, "}"},
		{token.ELSE, "else"}, {token.IF, "if"}, {token.LPAREN, "("}, {token.IDENT, "five"}, {token.GTE, ">="}, {token.IDENT, "ten"}, {token.OR, "||"}, {token.FALSE, "false"}, {token.RPAREN, ")"},
		{token.LBRACE, "{"}, {token.BREAK, "break"}, {token.SEMICOLON, ";"}, {token.RBRACE, "}"},
		{token.WHILE, "while"}, {token.LPAREN, "("}, {token.TRUE, "true"}, {token.RPAREN, ")"}, {token.LBRACE, "{"}, {token.CONTINUE, "continue"}, {token.SEMICOLON, ";"}, {token.RBRACE, "}"},
		{token.FOR, "for"}, {token.LPAREN, "("}, {token.VAR, "var"}, {token.IDENT, "i"}, {token.ASSIGN, "="}, {token.INT, "0"}, {token.SEMICOLON, ";"},
		{token.IDENT, "i"}, {token.LT, "<"}, {token.INT, "3"}, {token.SEMICOLON, ";"}, {token.IDENT, "i"}, {token.ASSIGN, "="}, {token.IDENT, "i"}, {token.PLUS, "+"}, {token.INT, "1"}, {token.RPAREN, ")"},
		{token.LBRACE, "{"}, {token.PRINT, "print"}, {token.LPAREN, "("}, {token.IDENT, "i"}, {token.RPAREN, ")"}, {token.SEMICOLON, ";"}, {token.RBRACE, "}"},
		{token.NULL, "null"}, {token.EQ, "=="}, {token.NULL, "null"}, {token.SEMICOLON, ";"},
		{token.INT, "2"}, {token.POWER, "^"}, {token.INT, "8"}, {token.SEMICOLON, ";"},
		{token.INT, "10"}, {token.PERCENT, "%"}, {token.INT, "3"}, {token.SEMICOLON, ";"},
		{token.BANG, "!"}, {token.TRUE, "true"}, {token.SEMICOLON, ";"},
		{token.EOF, ""},
	}

	l := New(input)
	for i, tt := range tests {
		tok := l.NextToken()
		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - token type incorrect. esperado=%q, obtenido=%q", i, tt.expectedType, tok.Type)
		}
		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal incorrecto. esperado=%q, obtenido=%q", i, tt.expectedLiteral, tok.Literal)
		}
	}
}

func TestProfessorCompatibilityKeywords(t *testing.T) {
	input := `let x = function(a) { if (a and true) { return a; } elseif (a or false) { return false; } };`
	expected := []token.TokenType{
		token.LET, token.IDENT, token.ASSIGN, token.FUNC, token.LPAREN, token.IDENT, token.RPAREN,
		token.LBRACE, token.IF, token.LPAREN, token.IDENT, token.AND, token.TRUE, token.RPAREN,
		token.LBRACE, token.RETURN, token.IDENT, token.SEMICOLON, token.RBRACE,
		token.ELSEIF, token.LPAREN, token.IDENT, token.OR, token.FALSE, token.RPAREN,
		token.LBRACE, token.RETURN, token.FALSE, token.SEMICOLON, token.RBRACE,
		token.RBRACE, token.SEMICOLON, token.EOF,
	}
	l := New(input)
	for i, expectedType := range expected {
		got := l.NextToken()
		if got.Type != expectedType {
			t.Fatalf("token %d: esperado %s, obtenido %s (%q)", i, expectedType, got.Type, got.Literal)
		}
	}
}

func TestIllegalCharacterAndUnclosedString(t *testing.T) {
	l := New("@ \"hola")
	first := l.NextToken()
	if first.Type != token.ILLEGAL {
		t.Fatalf("se esperaba ILLEGAL, obtenido %s", first.Type)
	}
	second := l.NextToken()
	if second.Type != token.ILLEGAL {
		t.Fatalf("se esperaba ILLEGAL por string sin cerrar, obtenido %s", second.Type)
	}
}
