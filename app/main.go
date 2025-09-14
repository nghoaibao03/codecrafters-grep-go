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
		os.Exit(2) // 1 means no lines were selected, >1 means error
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
		patternTokens := tokens[1 : len(tokens)-1] // remove ^ and $
		if len(patternTokens) != len(runes) {
			return false, nil
		}
		return matchAt(runes, patternTokens), nil
	}

	// Handle start anchor only: ^pattern
	if hasStartAnchor {
		return matchAt(runes, tokens[1:]), nil
	}
	
	// Handle end anchor only: pattern$
	if hasEndAnchor {
		patternTokens := tokens[:len(tokens)-1] // remove $
		if len(patternTokens) > len(runes) {
			return false, nil
		}
		// Check if the last part of runes matches the pattern
		startPos := len(runes) - len(patternTokens)
		return matchAt(runes[startPos:], patternTokens), nil
	}
	
	// No anchors, search anywhere in the string
	for start := 0; start < len(runes); start++ {
		if matchAt(runes[start:], tokens) {
			return true, nil
		}
	}

	return false, nil
}

// Tokenize regex-like pattern into tokens: \d, \w, [abc], [^abc], literal chars
func tokenize(p string) ([]string, error) {
	var tokens []string
	for i := 0; i < len(p); {
		switch {
		case p[i] == '\\':
			if i+1 < len(p) {
				tokens = append(tokens, p[i:i+2])
				i += 2
			} else {
				return nil, fmt.Errorf("invalid escape at end: %q", p)
			}
		case p[i] == '[': // character class
			j := strings.IndexByte(p[i:], ']')
			if j == -1 {
				return nil, fmt.Errorf("unterminated character class: %q", p[i:])
			}
			tokens = append(tokens, p[i:i+j+1])
			i += j + 1
		case p[i] == '^' && i == 0: 
			tokens = append(tokens, "^")
			i++
		case p[i] == '$' && i == len(p)-1: 
			tokens = append(tokens, "$")
			i++
		default: // single char
			_, size := utf8.DecodeRuneInString(p[i:])
			tokens = append(tokens, p[i:i+size])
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
	if len(runes) == 0 {
		return false
	}

	for i, tok := range tokens {
		if len(runes) == 0 {
			return false
		}
		r := runes[0]

		if !matchToken(r, tok) {
			return false
		}
		runes = runes[1:]
		if i == len(tokens)-1 {
			return true
		}
	}
	return true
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
