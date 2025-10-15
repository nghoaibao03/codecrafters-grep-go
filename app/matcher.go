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
	return m.matchLineInternal(line, pattern, false)
}

func (m *Matcher) matchLineInternal(line []byte, pattern string, skipAlternation bool) (bool, error) {
	lineStr := strings.TrimSpace(string(line))

	hasBackrefs := strings.Contains(pattern, "\\1") || strings.Contains(pattern, "\\2") || strings.Contains(pattern, "\\3")
	
	if hasBackrefs {
		return m.matchWithCaptures(lineStr, pattern)
	}

	if !skipAlternation && strings.Contains(pattern, "(") && strings.Contains(pattern, "|") && strings.Contains(pattern, ")") {
		start := strings.Index(pattern, "(")
		end := strings.Index(pattern[start:], ")") + start
		if end > start {
			prefix := pattern[:start]
			suffix := pattern[end+1:]
			alternatives := strings.Split(pattern[start+1:end], "|")

			for _, alt := range alternatives {
				testPattern := prefix + strings.TrimSpace(alt) + suffix
				matched, err := m.matchLineInternal([]byte(lineStr), testPattern, true)
				if err != nil {
					continue
				}
				if matched {
					return true, nil
				}
			}
			return false, nil
		}
	}

	tokens, err := m.tokenizer.Tokenize(pattern)
	if err != nil {
		return false, err
	}

	runes := []rune(lineStr)

	hasStartAnchor := len(tokens) > 0 && tokens[0] == "^"
	hasEndAnchor := len(tokens) > 0 && tokens[len(tokens)-1] == "$"

	if hasStartAnchor && hasEndAnchor {
		patternTokens := tokens[1 : len(tokens)-1]
		return m.matchAtExact(runes, patternTokens), nil
	}

	if hasStartAnchor {
		return m.matchAtPartial(runes, tokens[1:]), nil
	}

	if hasEndAnchor {
		patternTokens := tokens[:len(tokens)-1]
		return m.matchAtEnd(runes, patternTokens), nil
	}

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

	if runeIndex >= len(runes) {
		if strings.HasSuffix(token, "?") {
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

			if m.matchAtPartialBacktrack(runes, tokens, tokenIndex+1, runeIndex+matchCount) {
				return true
			}
		}

		return false
	} else if strings.HasSuffix(token, "?") {
		baseToken := token[:len(token)-1]

		if m.matchAtPartialBacktrack(runes, tokens, tokenIndex+1, runeIndex) {
			return true
		}

		if runeIndex < len(runes) && m.matchToken(runes[runeIndex], baseToken) {
			if m.matchAtPartialBacktrack(runes, tokens, tokenIndex+1, runeIndex+1) {
				return true
			}
		}

		return false
	} else {
		if !m.matchToken(runes[runeIndex], token) {
			return false
		}
		return m.matchAtPartialBacktrack(runes, tokens, tokenIndex+1, runeIndex+1)
	}
}

func (m *Matcher) matchAtEnd(runes []rune, tokens []string) bool {
	for start := 0; start <= len(runes); start++ {
		if m.matchAtExact(runes[start:], tokens) {
			return true
		}
	}
	return false
}

func (m *Matcher) matchToken(r rune, token string) bool {
	switch token {
	case "\\d":
		return unicode.IsDigit(r)
	case "\\w":
		return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
	case "\\s":
		return unicode.IsSpace(r)
	case "\\D":
		return !unicode.IsDigit(r)
	case "\\W":
		return !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_')
	case "\\S":
		return !unicode.IsSpace(r)
	case ".":
		return r != '\n'
	case "\\n":
		return r == '\n'
	case "\\t":
		return r == '\t'
	case "\\r":
		return r == '\r'
	}

	if strings.HasPrefix(token, "\\") && len(token) == 2 {
		switch token[1] {
		case '.', '^', '$', '*', '+', '?', '[', ']', '(', ')', '|', '\\':
			return r == rune(token[1])
		}
	}

	if strings.HasPrefix(token, "[^") && strings.HasSuffix(token, "]") {
		chars := token[2 : len(token)-1]
		return !strings.ContainsRune(chars, r)
	}
	if strings.HasPrefix(token, "[") && strings.HasSuffix(token, "]") {
		chars := token[1 : len(token)-1]
		// Handle character ranges like [a-z], [0-9]
		for i := 0; i < len(chars); i++ {
			if i+2 < len(chars) && chars[i+1] == '-' {
				if r >= rune(chars[i]) && r <= rune(chars[i+2]) {
					return true
				}
				i += 2
			} else {
				if r == rune(chars[i]) {
					return true
				}
			}
		}
		return false
	}

	return string(r) == token
}

func (m *Matcher) matchWithCaptures(line, pattern string) (bool, error) {
	captures := make(map[int]string)
	
	if len(pattern) > 0 && pattern[0] == '^' {
		return m.matchWithCapturesAt(line, pattern, captures), nil
	}
	
	for start := 0; start <= len(line); start++ {
		if m.matchWithCapturesAt(line[start:], pattern, captures) {
			return true, nil
		}
	}
	
	return false, nil
}

func (m *Matcher) matchWithCapturesAt(line, pattern string, captures map[int]string) bool {
	lineIdx := 0
	patternIdx := 0
	groupNum := 0
	
	if len(pattern) > 0 && pattern[0] == '^' {
		patternIdx = 1
	}
	
	for patternIdx < len(pattern) && lineIdx <= len(line) {
		if pattern[patternIdx] == '$' {
			return lineIdx == len(line) && patternIdx == len(pattern)-1
		}
		
		if patternIdx+1 < len(pattern) && pattern[patternIdx] == '\\' {
			if pattern[patternIdx+1] >= '1' && pattern[patternIdx+1] <= '9' {
				groupRef := int(pattern[patternIdx+1] - '0')
				if captured, exists := captures[groupRef]; exists {
					if lineIdx + len(captured) <= len(line) && line[lineIdx:lineIdx+len(captured)] == captured {
						lineIdx += len(captured)
						patternIdx += 2
						continue
					} else {
						return false
					}
				} else {
					return false
				}
			}
		}
		
		if pattern[patternIdx] == '(' {
			depth := 1
			groupStart := patternIdx + 1
			groupEnd := groupStart
			
			for groupEnd < len(pattern) && depth > 0 {
				if pattern[groupEnd] == '(' {
					depth++
				} else if pattern[groupEnd] == ')' {
					depth--
				}
				if depth > 0 {
					groupEnd++
				}
			}
			
			if depth == 0 {
				groupNum++
				groupPattern := pattern[groupStart:groupEnd]
				
				for captureLen := len(line) - lineIdx; captureLen >= 1; captureLen-- {
					candidate := line[lineIdx:lineIdx+captureLen]
					
					if m.simpleMatch(candidate, groupPattern) {
						captures[groupNum] = candidate
						
						tempLineIdx := lineIdx + captureLen
						tempPatternIdx := groupEnd + 1
						
						if tempPatternIdx >= len(pattern) {
							lineIdx = tempLineIdx
							patternIdx = tempPatternIdx
							goto nextChar
						}
						
						restPattern := pattern[tempPatternIdx:]
						restLine := line[tempLineIdx:]
						
						if m.matchWithCapturesAt(restLine, restPattern, captures) {
							return true
						}
					}
				}
				
				delete(captures, groupNum)
				return false
			}
		}
		
		if pattern[patternIdx] == '[' {
			classEnd := patternIdx
			for classEnd < len(pattern) && pattern[classEnd] != ']' {
				classEnd++
			}
			if classEnd < len(pattern) {
				classPattern := pattern[patternIdx:classEnd+1]
				
				if classEnd+1 < len(pattern) && pattern[classEnd+1] == '+' {
					matched := 0
					for lineIdx < len(line) {
						char := string(line[lineIdx])
						if m.matchCharacterClass(char, classPattern) {
							matched++
							lineIdx++
						} else {
							break
						}
					}
					if matched > 0 {
						patternIdx = classEnd + 2 
						goto nextChar
					} else {
						return false
					}
				} else {
					if lineIdx < len(line) {
						char := string(line[lineIdx])
						if m.matchCharacterClass(char, classPattern) {
							lineIdx++
							patternIdx = classEnd + 1
							goto nextChar
						}
					}
					return false
				}
			}
		}
		
		if lineIdx < len(line) && (pattern[patternIdx] == '.' || pattern[patternIdx] == line[lineIdx]) {
			lineIdx++
			patternIdx++
		} else {
			return false
		}
		
		nextChar:
	}
	
	return patternIdx >= len(pattern)
}

func (m *Matcher) simpleMatch(text, pattern string) bool {
	if len(text) == 0 {
		return false
	}
	
	if pattern == "\\w+" {
		for _, r := range text {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
				return false
			}
		}
		return true
	}
	
	if pattern == "\\d+" {
		for _, r := range text {
			if !unicode.IsDigit(r) {
				return false
			}
		}
		return true
	}
	
	if strings.HasPrefix(pattern, "[") && strings.HasSuffix(pattern, "]+") {
		classPattern := pattern[:len(pattern)-1]
		return m.matchCharacterClass(text, classPattern)
	}
	
	if len(pattern) == 2 && pattern[1] == '+' {
		char := pattern[0]
		for _, r := range text {
			if char == '.' || byte(r) == char {
				continue
			} else {
				return false
			}
		}
		return true
	}
	
	return text == pattern
}

func (m *Matcher) matchCharacterClass(text, classPattern string) bool {
	if len(text) == 0 || len(classPattern) < 3 {
		return false
	}
	
	if !strings.HasPrefix(classPattern, "[") || !strings.HasSuffix(classPattern, "]") {
		return false
	}
	
	chars := classPattern[1 : len(classPattern)-1]
	isNegated := strings.HasPrefix(chars, "^")
	if isNegated {
		chars = chars[1:] 
	}
	
	for _, r := range text {
		charMatches := false
		
		for _, classChar := range chars {
			if r == classChar {
				charMatches = true
				break
			}
		}
		
		if isNegated {
			charMatches = !charMatches
		}
		
		if !charMatches {
			return false
		}
	}
	
	return true
}
