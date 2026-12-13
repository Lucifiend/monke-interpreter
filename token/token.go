package token

// define a new type TokenType, underlying type is string
type TokenType string

// define a new type, whose underlying type is a struct, having fields Type <type is TokenType> and whatever for the next
type Token struct {
	Type    TokenType
	Literal string
}

// now, define the tokens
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

var keywords = map[string]TokenType{
	"fn":  FUNCTION,
	"let": LET,
}

// go syntax stuff, looking up stuff on a map returns two types, the value expected and the bool representing successful lookup
// ; found after the if statement is for running { ... } only when found is true
// LookupIdent
func LookupIdent(ident string) TokenType {
	if tok, found := keywords[ident]; found {
		return tok
	}
	return IDENT
}
