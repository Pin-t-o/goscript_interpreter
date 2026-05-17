package lexer

import (
	"fmt"
	"strings"

	"goscript/token"
)

// Lexer turns raw source code into a stream of tokens.
type Lexer struct {
	input        string
	position     int  // current character index
	readPosition int  // next character index
	ch           byte // current character
	line         int
	column       int
}

func New(input string) *Lexer {
	l := &Lexer{input: input, line: 1, column: 0}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPosition]
	}

	l.position = l.readPosition
	l.readPosition++

	if l.ch == '\n' {
		l.line++
		l.column = 0
	} else {
		l.column++
	}
}

func (l *Lexer) peekChar() byte {
	if l.readPosition >= len(l.input) {
		return 0
	}
	return l.input[l.readPosition]
}

func (l *Lexer) NextToken() token.Token {
	l.skipWhitespaceAndComments()

	line, col := l.line, l.column
	var tok token.Token

	switch l.ch {
	case '=':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = l.newToken(token.EQ, string(ch)+string(l.ch), line, col)
		} else {
			tok = l.newToken(token.ASSIGN, string(l.ch), line, col)
		}
	case '+':
		tok = l.newToken(token.PLUS, string(l.ch), line, col)
	case '-':
		tok = l.newToken(token.MINUS, string(l.ch), line, col)
	case '*':
		tok = l.newToken(token.ASTERISK, string(l.ch), line, col)
	case '/':
		tok = l.newToken(token.SLASH, string(l.ch), line, col)
	case '%':
		tok = l.newToken(token.PERCENT, string(l.ch), line, col)
	case '^':
		tok = l.newToken(token.POWER, string(l.ch), line, col)
	case '!':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = l.newToken(token.NOT_EQ, string(ch)+string(l.ch), line, col)
		} else {
			tok = l.newToken(token.BANG, string(l.ch), line, col)
		}
	case '<':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = l.newToken(token.LTE, string(ch)+string(l.ch), line, col)
		} else {
			tok = l.newToken(token.LT, string(l.ch), line, col)
		}
	case '>':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = l.newToken(token.GTE, string(ch)+string(l.ch), line, col)
		} else {
			tok = l.newToken(token.GT, string(l.ch), line, col)
		}
	case '&':
		if l.peekChar() == '&' {
			l.readChar()
			tok = l.newToken(token.AND, "&&", line, col)
		} else {
			tok = l.newToken(token.ILLEGAL, fmt.Sprintf("carácter ilegal '&' en línea %d, columna %d", line, col), line, col)
		}
	case '|':
		if l.peekChar() == '|' {
			l.readChar()
			tok = l.newToken(token.OR, "||", line, col)
		} else {
			tok = l.newToken(token.ILLEGAL, fmt.Sprintf("carácter ilegal '|' en línea %d, columna %d", line, col), line, col)
		}
	case ',':
		tok = l.newToken(token.COMMA, string(l.ch), line, col)
	case ';':
		tok = l.newToken(token.SEMICOLON, string(l.ch), line, col)
	case '(':
		tok = l.newToken(token.LPAREN, string(l.ch), line, col)
	case ')':
		tok = l.newToken(token.RPAREN, string(l.ch), line, col)
	case '{':
		tok = l.newToken(token.LBRACE, string(l.ch), line, col)
	case '}':
		tok = l.newToken(token.RBRACE, string(l.ch), line, col)
	case '"':
		literal, ok := l.readString()
		if !ok {
			return l.newToken(token.ILLEGAL, fmt.Sprintf("string sin cerrar en línea %d, columna %d", line, col), line, col)
		}
		return l.newToken(token.STRING, literal, line, col)
	case 0:
		tok = l.newToken(token.EOF, "", line, col)
	default:
		if isLetter(l.ch) {
			literal := l.readIdentifier()
			return l.newToken(token.LookupIdent(literal), literal, line, col)
		}
		if isDigit(l.ch) {
			literal, typ := l.readNumber()
			return l.newToken(typ, literal, line, col)
		}
		tok = l.newToken(token.ILLEGAL, fmt.Sprintf("carácter ilegal '%s' en línea %d, columna %d", string(l.ch), line, col), line, col)
	}

	l.readChar()
	return tok
}

func (l *Lexer) newToken(t token.TokenType, literal string, line, col int) token.Token {
	return token.Token{Type: t, Literal: literal, Line: line, Column: col}
}

func (l *Lexer) skipWhitespaceAndComments() {
	for {
		for l.ch == ' ' || l.ch == '\t' || l.ch == '\r' || l.ch == '\n' {
			l.readChar()
		}
		if l.ch == '/' && l.peekChar() == '/' {
			for l.ch != '\n' && l.ch != 0 {
				l.readChar()
			}
			continue
		}
		break
	}
}

func (l *Lexer) readIdentifier() string {
	pos := l.position
	for isLetter(l.ch) || isDigit(l.ch) {
		l.readChar()
	}
	return l.input[pos:l.position]
}

func (l *Lexer) readNumber() (string, token.TokenType) {
	pos := l.position
	typ := token.INT
	for isDigit(l.ch) {
		l.readChar()
	}
	if l.ch == '.' && isDigit(l.peekChar()) {
		typ = token.FLOAT
		l.readChar()
		for isDigit(l.ch) {
			l.readChar()
		}
	}
	return l.input[pos:l.position], typ
}

func (l *Lexer) readString() (string, bool) {
	var sb strings.Builder
	l.readChar() // consume opening quote
	for l.ch != '"' && l.ch != 0 {
		if l.ch == '\\' {
			switch l.peekChar() {
			case 'n':
				sb.WriteByte('\n')
				l.readChar()
			case 't':
				sb.WriteByte('\t')
				l.readChar()
			case '"':
				sb.WriteByte('"')
				l.readChar()
			case '\\':
				sb.WriteByte('\\')
				l.readChar()
			default:
				sb.WriteByte(l.ch)
			}
		} else {
			sb.WriteByte(l.ch)
		}
		l.readChar()
	}
	if l.ch == 0 {
		return sb.String(), false
	}
	l.readChar() // consume closing quote
	return sb.String(), true
}

func isLetter(ch byte) bool {
	return ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z') || ch == '_'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}
