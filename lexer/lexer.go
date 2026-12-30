package lexer

import (
	"github.com/lucifiend/monke-interpreter/token"
)

// quick sanity check/ notes / writing down thought process and whys
// for defining the lexer and related functions here.
// a lexer is the component/ thing?? that takes
// the string input, reads and associates it with respective token?
// this would mean I need to read the char from the input
// then run a switch case to match with the respective token.

// source string -> array tokens here for lexer
// an example is
// "let a = 1;" -> [ LET, IDENTIFIER("a"), ... ]

type Lexer struct {
	input        string
	position     int // current char
	readPosition int // reads one after the current position, req for eof
	ch           byte
}

// readChar reads the character, and puts the next read position.
func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPosition]
	}
	l.position = l.readPosition
	l.readPosition += 1
}

// New is the initialising function, returns a pointer to the created lexer
func New(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

// NextToken is the switch case to assign with respective token, modify this whenever adding a new token.
func (l *Lexer) NextToken() token.Token {
	var tok token.Token
	l.skipWhitespace()

	switch l.ch {
	case '=':
		tok = newToken(token.ASSIGN, l.ch)
	case ';':
		tok = newToken(token.SEMICOLON, l.ch)
	case '(':
		tok = newToken(token.LPAREN, l.ch)
	case ')':
		tok = newToken(token.RPAREN, l.ch)
	case ',':
		tok = newToken(token.COMMA, l.ch)
	case '+':
		tok = newToken(token.PLUS, l.ch)
	case '{':
		tok = newToken(token.LBRACE, l.ch)
	case '}':
		tok = newToken(token.RBRACE, l.ch)
	case 0:
		tok.Type = token.EOF
		tok.Literal = ""
	default:
		if isLetter(l.ch) {
			// cuz variable names can be more than 1 letter
			tok.Literal = l.readIdentifier()
			tok.Type = token.LookupIdent(tok.Literal)
			return tok
		} else if isDigit(l.ch) {
			tok.Type = token.INT
			tok.Literal = l.readNumber()
			return tok

		} else {
			tok = newToken(token.ILLEGAL, l.ch)
		}
	}
	l.readChar()
	return tok
}

func newToken(tokenType token.TokenType, ch byte) token.Token {
	return token.Token{Type: tokenType, Literal: string(ch)}
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		l.readChar()
	}
}

// go string slicing, readPosition is always one ahead
// this is where changing stuff for what variable/identifier/symbol/ whatever needs to be changed.
// rn allows first char to be in isLetter, rest can include digit as well
func (l *Lexer) readIdentifier() string {
	start_pos := l.position
	if isLetter(l.ch) {
		l.readChar()
	}
	for isLetter(l.ch) || isDigit(l.ch) {
		l.readChar()
	}
	return l.input[start_pos:l.readPosition]
}

func (l *Lexer) readNumber() string {
	start_pos := l.position
	for isDigit(l.ch) {
		l.readChar()
	}
	return l.input[start_pos:l.readPosition]
}

// helper functions
func isLetter(ch byte) bool {
	return ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z') || ch == '_'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}
