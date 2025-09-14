package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type Tokenizer struct{}

func NewTokenizer() *Tokenizer {
	return &Tokenizer{}
}

func (t *Tokenizer) Tokenize(pattern string) ([]string, error) {
	var tokens []string
	for i := 0; i < len(pattern); {
		switch {
		case pattern[i] == '\\':
			if i+1 < len(pattern) {
				token := pattern[i : i+2]
				if i+2 < len(pattern) && (pattern[i+2] == '+' || pattern[i+2] == '?') {
					token += string(pattern[i+2])
					i += 3
				} else {
					i += 2
				}
				tokens = append(tokens, token)
			} else {
				return nil, fmt.Errorf("invalid escape at end: %q", pattern)
			}
		case pattern[i] == '[':
			j := strings.IndexByte(pattern[i:], ']')
			if j == -1 {
				return nil, fmt.Errorf("unterminated character class: %q", pattern[i:])
			}
			token := pattern[i : i+j+1]
			endPos := i + j + 1
			if endPos < len(pattern) && (pattern[endPos] == '+' || pattern[endPos] == '?') {
				token += string(pattern[endPos])
				endPos++
			}
			tokens = append(tokens, token)
			i = endPos
		case pattern[i] == '^' && i == 0:
			tokens = append(tokens, "^")
			i++
		case pattern[i] == '$' && i == len(pattern)-1:
			tokens = append(tokens, "$")
			i++
		case pattern[i] == '+' || pattern[i] == '?':
			return nil, fmt.Errorf("unexpected quantifier at position %d", i)
		default:
			_, size := utf8.DecodeRuneInString(pattern[i:])
			token := pattern[i : i+size]
			if i+size < len(pattern) && (pattern[i+size] == '+' || pattern[i+size] == '?') {
				token += string(pattern[i+size])
				size++
			}
			tokens = append(tokens, token)
			i += size
		}
	}
	return tokens, nil
}
