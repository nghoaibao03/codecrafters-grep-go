package main

import (
	"strings"
	"unicode"
)

type Matcher struct {
	tokenizer *Tokenizer
}

func NewMatcher() *Matcher {
	return &Matcher{
		tokenizer: NewTokenizer(),
	}
}

func (m *Matcher) MatchLine(line []byte, pattern string) (bool, error) {
	tokens, err := m.tokenizer.Tokenize(pattern)
	if err != nil {
		return false, err
	}

	lineStr := strings.TrimSpace(string(line))
	runes := []rune(lineStr)

	hasStartAnchor := len(tokens) > 0 && tokens[0] == "^"
	hasEndAnchor := len(tokens) > 0 && tokens[len(tokens)-1] == "$"

	// Handle both anchors: ^pattern$
	if hasStartAnchor && hasEndAnchor {
		patternTokens := tokens[1 : len(tokens)-1]
		return m.matchAtExact(runes, patternTokens), nil
	}

	// Handle start anchor only: ^pattern
	if hasStartAnchor {
		return m.matchAtPartial(runes, tokens[1:]), nil
	}

	// Handle end anchor only: pattern$
	if hasEndAnchor {
		patternTokens := tokens[:len(tokens)-1] // remove $
		return m.matchAtEnd(runes, patternTokens), nil
	}

	// No anchors, search anywhere in the string
	for start := 0; start < len(runes); start++ {
		if m.matchAtPartial(runes[start:], tokens) {
			return true, nil
		}
	}

	return false, nil
}

// matchAtExact requires consuming all runes exactly
func (m *Matcher) matchAtExact(runes []rune, tokens []string) bool {
	if len(tokens) == 0 {
		return len(runes) == 0
	}

	runeIndex := 0
	for _, token := range tokens {
		if strings.HasSuffix(token, "+") {
			baseToken := token[:len(token)-1]
			matchCount := 0
			for runeIndex < len(runes) && m.matchToken(runes[runeIndex], baseToken) {
				matchCount++
				runeIndex++
			}
			if matchCount == 0 {
				return false
			}
		} else if strings.HasSuffix(token, "?") {
			baseToken := token[:len(token)-1]
			if runeIndex < len(runes) && m.matchToken(runes[runeIndex], baseToken) {
				runeIndex++
			}
		} else {
			if runeIndex >= len(runes) {
				return false
			}
			if !m.matchToken(runes[runeIndex], token) {
				return false
			}
			runeIndex++
		}
	}
	return runeIndex == len(runes)
}

// matchAtPartial allows partial matching using backtracking
func (m *Matcher) matchAtPartial(runes []rune, tokens []string) bool {
	if len(tokens) == 0 {
		return true
	}
	return m.matchAtPartialBacktrack(runes, tokens, 0, 0)
}

// matchAtPartialBacktrack implements backtracking for quantifiers
func (m *Matcher) matchAtPartialBacktrack(runes []rune, tokens []string, tokenIndex, runeIndex int) bool {
	if tokenIndex >= len(tokens) {
		return true
	}

	token := tokens[tokenIndex]

	// If no more runes, check if remaining tokens can all be optional (?)
	if runeIndex >= len(runes) {
		if strings.HasSuffix(token, "?") {
			// This token is optional, try skipping it
			return m.matchAtPartialBacktrack(runes, tokens, tokenIndex+1, runeIndex)
		} else {
			return false
		}
	}

	if strings.HasSuffix(token, "+") {
		baseToken := token[:len(token)-1]

		matchCount := 0
		for runeIndex+matchCount < len(runes) && m.matchToken(runes[runeIndex+matchCount], baseToken) {
			matchCount++

			// Try to match the rest of the pattern with this many matches
			if m.matchAtPartialBacktrack(runes, tokens, tokenIndex+1, runeIndex+matchCount) {
				return true
			}
		}

		return false
	} else if strings.HasSuffix(token, "?") {
		baseToken := token[:len(token)-1]

		// Try matching 0 times (skip this token)
		if m.matchAtPartialBacktrack(runes, tokens, tokenIndex+1, runeIndex) {
			return true
		}

		// Try matching 1 time
		if runeIndex < len(runes) && m.matchToken(runes[runeIndex], baseToken) {
			if m.matchAtPartialBacktrack(runes, tokens, tokenIndex+1, runeIndex+1) {
				return true
			}
		}

		return false
	} else {
		// Normal token: must match exactly once
		if !m.matchToken(runes[runeIndex], token) {
			return false
		}
		return m.matchAtPartialBacktrack(runes, tokens, tokenIndex+1, runeIndex+1)
	}
}

// matchAtEnd tries to match at the end of the string
func (m *Matcher) matchAtEnd(runes []rune, tokens []string) bool {
	for start := 0; start <= len(runes); start++ {
		if m.matchAtExact(runes[start:], tokens) {
			return true
		}
	}
	return false
}

// matchToken matches a single rune against a token
func (m *Matcher) matchToken(r rune, token string) bool {
	switch token {
	case "\\d":
		return unicode.IsDigit(r)
	case "\\w":
		return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
	case ".":
		return true // . matches any character
	}
	if strings.HasPrefix(token, "[^") && strings.HasSuffix(token, "]") {
		chars := token[2 : len(token)-1]
		return !strings.ContainsRune(chars, r)
	}
	if strings.HasPrefix(token, "[") && strings.HasSuffix(token, "]") {
		chars := token[1 : len(token)-1]
		return strings.ContainsRune(chars, r)
	}
	// literal match
	return string(r) == token
}
