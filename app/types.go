package main

type TokenType int

const (
	TokenLiteral TokenType = iota
	TokenDigit
	TokenWord
	TokenCharClass
	TokenNegCharClass
	TokenStartAnchor
	TokenEndAnchor
	TokenQuantifierPlus
	TokenQuantifierQuestion
)

type Token struct {
	Type      TokenType
	Value     string
	BaseToken string
}

type MatchResult struct {
	Matched bool
	Error   error
}
