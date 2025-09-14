package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Ensures gofmt doesn't remove the "bytes" import above (feel free to remove this!)
var _ = bytes.ContainsAny

// Usage: echo <input_text> | your_program.sh -E <pattern>

func main() {
	if len(os.Args) < 3 || os.Args[1] != "-E" {
		fmt.Fprintf(os.Stderr, "usage: mygrep -E <pattern>\n")
		os.Exit(2)
	}

	pattern := os.Args[2]

	line, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: read input text: %v\n", err)
		os.Exit(2)
	}

	ok, err := matchLine(line, pattern)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(2)
	}

	if !ok {
		os.Exit(1)
	}
}

// matchLine now supports multi-token patterns
func matchLine(line []byte, pattern string) (bool, error) {
	tokens, err := tokenize(pattern)
	if err != nil {
		return false, err
	}

	// Remove trailing whitespace from input
	lineStr := strings.TrimSpace(string(line))
	runes := []rune(lineStr)

	hasStartAnchor := len(tokens) > 0 && tokens[0] == "^"
	hasEndAnchor := len(tokens) > 0 && tokens[len(tokens)-1] == "$"

	// Handle both anchors: ^pattern$
	if hasStartAnchor && hasEndAnchor {
		patternTokens := tokens[1 : len(tokens)-1]
		return matchAtExact(runes, patternTokens), nil
	}

	// Handle start anchor only: ^pattern
	if hasStartAnchor {
		return matchAtPartial(runes, tokens[1:]), nil
	}

	// Handle end anchor only: pattern$
	if hasEndAnchor {
		patternTokens := tokens[:len(tokens)-1] // remove $
		return matchAtEnd(runes, patternTokens), nil
	}

	// No anchors, search anywhere in the string
	for start := 0; start < len(runes); start++ {
		if matchAtPartial(runes[start:], tokens) {
			return true, nil
		}
	}

	return false, nil
}

func tokenize(p string) ([] string, error) {
	var tokens []string
	for i := 0; i < len(p); {
		switch {
		case p[i] == '\\':
			if i+1 < len(p) {
				token := p[i : i+2]
				// Check if next character is a quantifier
				if i+2 < len(p) && (p[i+2] == '+' || p[i+2] == '?') {
					token += string(p[i+2])
					i += 3
				} else {
					i += 2
				}
				tokens = append(tokens, token)
			} else {
				return nil, fmt.Errorf("invalid escape at end: %q", p)
			}
		case p[i] == '[':
			j := strings.IndexByte(p[i:], ']')
			if j == -1 {
				return nil, fmt.Errorf("unterminated character class: %q", p[i:])
			}
			token := p[i : i+j+1]
			endPos := i + j + 1
			// Check if next character is a quantifier
			if endPos < len(p) && (p[endPos] == '+' || p[endPos] == '?') {
				token += string(p[endPos])
				endPos++
			}
			tokens = append(tokens, token)
			i = endPos
		case p[i] == '^' && i == 0:
			tokens = append(tokens, "^")
			i++
		case p[i] == '$' && i == len(p)-1:
			tokens = append(tokens, "$")
			i++
		case p[i] == '+' || p[i] == '?':
			return nil, fmt.Errorf("unexpected quantifier at position %d", i)
		default:
			_, size := utf8.DecodeRuneInString(p[i:])
			token := p[i : i+size]
			if i+size < len(p) && (p[i+size] == '+' || p[i+size] == '?') {
				token += string(p[i+size])
				size++
			}
			tokens = append(tokens, token)
			i += size
		}
	}
	return tokens, nil
}

// Try to match tokens against runes starting at the beginning
func matchAt(runes []rune, tokens []string) bool {
	if len(tokens) == 0 {
		return true
	}

	runeIndex := 0
	for _, token := range tokens {
		if strings.HasSuffix(token, "+") {
			// Handle quantifier +: one or more
			baseToken := token[:len(token)-1]
			matchCount := 0

			// Must match at least once
			for runeIndex < len(runes) && matchToken(runes[runeIndex], baseToken) {
				matchCount++
				runeIndex++
			}

			if matchCount == 0 {
				return false
			}
		} else {
			// Normal token: must match exactly once
			if runeIndex >= len(runes) {
				return false
			}
			if !matchToken(runes[runeIndex], token) {
				return false
			}
			runeIndex++
		}
	}

	return runeIndex == len(runes)
}

// Exact match - must consume all runes
func matchAtExact(runes []rune, tokens []string) bool {
	if len(tokens) == 0 {
		return len(runes) == 0
	}

	runeIndex := 0
	for _, token := range tokens {
		if strings.HasSuffix(token, "+") {
			baseToken := token[:len(token)-1]
			matchCount := 0
			for runeIndex < len(runes) && matchToken(runes[runeIndex], baseToken) {
				matchCount++
				runeIndex++
			}
			if matchCount == 0 {
				return false
			}
		} else {
			if runeIndex >= len(runes) {
				return false
			}
			if !matchToken(runes[runeIndex], token) {
				return false
			}
			runeIndex++
		}
	}
	return runeIndex == len(runes)
}

// Partial match - don't need to consume all runes
func matchAtPartial(runes []rune, tokens []string) bool {
	if len(tokens) == 0 {
		return true
	}

	return matchAtPartialBacktrack(runes, tokens, 0, 0)
}

// Backtracking matcher for partial matches
func matchAtPartialBacktrack(runes []rune, tokens []string, tokenIndex, runeIndex int) bool {
	if tokenIndex >= len(tokens) {
		return true
	}

	token := tokens[tokenIndex]
	
	// If no more runes, check if remaining tokens can all be optional (?)
	if runeIndex >= len(runes) {
		if strings.HasSuffix(token, "?") {
			return matchAtPartialBacktrack(runes, tokens, tokenIndex+1, runeIndex)
		} else {
			return false
		}
	}

	if strings.HasSuffix(token, "+") {
		baseToken := token[:len(token)-1]

		matchCount := 0
		for runeIndex+matchCount < len(runes) && matchToken(runes[runeIndex+matchCount], baseToken) {
			matchCount++

			// Try to match the rest of the pattern with this many matches
			if matchAtPartialBacktrack(runes, tokens, tokenIndex+1, runeIndex+matchCount) {
				return true
			}
		}

		return false
	} else if strings.HasSuffix(token, "?") {
		baseToken := token[:len(token)-1]
		
		// Try matching 0 times (skip this token)
		if matchAtPartialBacktrack(runes, tokens, tokenIndex+1, runeIndex) {
			return true
		}
		
		// Try matching 1 time
		if runeIndex < len(runes) && matchToken(runes[runeIndex], baseToken) {
			if matchAtPartialBacktrack(runes, tokens, tokenIndex+1, runeIndex+1) {
				return true
			}
		}
		
		return false
	} else {
		// Normal token: must match exactly once
		if !matchToken(runes[runeIndex], token) {
			return false
		}
		return matchAtPartialBacktrack(runes, tokens, tokenIndex+1, runeIndex+1)
	}
}

// Match at end
func matchAtEnd(runes []rune, tokens []string) bool {
	for start := 0; start <= len(runes); start++ {
		if matchAtExact(runes[start:], tokens) {
			return true
		}
	}
	return false
}

// Match single rune against a token
func matchToken(r rune, token string) bool {
	switch token {
	case "\\d":
		return unicode.IsDigit(r)
	case "\\w":
		return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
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
