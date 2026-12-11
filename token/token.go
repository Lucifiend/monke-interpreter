package token

// define a new type TokenType, underlying type is string
type TokenType string

// define a new type, whose underlying type is a struct, having fields Type <type is TokenType> and whatever for the next
type Token struct {
	Type    TokenType
	Literal string
}

// now, define the tokens ig?
// huh, this is somewhere c could have used macros for later in the lexer

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	// Identifiers + literals
	IDENT = "IDENT" // add, foobar, x, y, ...
	INT   = "INT"   // 1343456

	// Operators
	ASSIGN = "="
	PLUS   = "+"

	// Delimiters
	COMMA     = ","
	SEMICOLON = ";"
	LPAREN    = "("
	RPAREN    = ")"
	LBRACE    = "{"
	RBRACE    = "}"

	// Keywords
	FUNCTION = "FUNCTION"
	LET      = "LET"
)
