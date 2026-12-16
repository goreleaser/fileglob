package fileglob

import (
	"strings"

	"github.com/gobwas/glob"
	"github.com/gobwas/glob/syntax"
)

// ValidPattern returns an error if the pattern is invalid.
func ValidPattern(pattern string) error {
	_, err := glob.Compile(pattern, separatorRune)
	return err //nolint:wrapcheck
}

// ContainsMatchers determines whether the pattern contains any type of glob
// matcher. It will also return false if the pattern is an invalid expression.
func ContainsMatchers(pattern string) bool {
	if ValidPattern(pattern) != nil {
		return false
	}

	_, hasMatchers := literalPrefix(pattern)
	return hasMatchers
}

// literalPrefix reads the unescaped text before the first matcher in a
// validated pattern and reports whether a matcher follows.
func literalPrefix(pattern string) (string, bool) {
	lexer := syntax.NewLexer(pattern)
	var text strings.Builder
	for {
		token := lexer.Next()
		switch token.Type {
		case syntax.Text:
			text.WriteString(token.Data)
		case syntax.EOF:
			return text.String(), false
		default:
			return text.String(), true
		}
	}
}

// staticPrefix returns the complete path elements before the first matcher
// in a validated pattern and reports whether a matcher follows.
func staticPrefix(pattern string) (string, bool) {
	prefix, hasMatchers := literalPrefix(pattern)
	if hasMatchers {
		lastSeparator := strings.LastIndex(prefix, separatorString)
		prefix = prefix[:lastSeparator+1]
	}

	parts := strings.FieldsFunc(prefix, func(r rune) bool { return r == separatorRune })
	prefix = strings.Join(parts, separatorString)
	if strings.HasPrefix(pattern, separatorString) {
		return separatorString + prefix, hasMatchers
	}
	if prefix == "" {
		return ".", hasMatchers
	}
	return prefix, hasMatchers
}
