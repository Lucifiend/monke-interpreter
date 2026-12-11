package lexer

import (
	"github.com/lucifiend/monke-interpreter/token"
)

// quick sanity check/ notes / writing down thought process and whys
// for defining the lexer and related functions here.
// a lexer is the component/ thing?? that takes
// the string input, reads and associates it with respective token?
// this would mean I need to read the char from the input
// then run a switch/ match with the respective token.

// todo: think why both position and readPosition is req

// source -> tokens here for lexer
// let a = 1 -> array with LET, IDENTIFIER("x"), ...

type Lexer struct {
	input        string
	position     int // current char, start of token?
	readPosition int // reads one after the current position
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

// New is the initialising function, returns a pointer to the lexer
func New(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

func (l *Lexer) NextToken() token.Token {
	var tok token.Token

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
	}
	l.readChar()
	return tok
}

func newToken(tokenType token.TokenType, ch byte) token.Token {
	return token.Token{Type: tokenType, Literal: string(ch)}
}
