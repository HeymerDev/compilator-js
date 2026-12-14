// Package lexer splits one line of Costeñol source into tokens.
//
// Costeñol has exactly one statement per line, so the lexer works on a single
// line at a time and never sees a newline.
package lexer

import (
	"fmt"
	"unicode"

	"github.com/HeymerDev/compilator-js/internal/token"
)

// Error is a lexical error at a position in the line.
type Error struct {
	Pos token.Pos
	Msg string
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s", e.Pos, e.Msg) }

var punctuation = map[rune]token.Kind{
	'.': token.Dot,
	',': token.Comma,
	'=': token.Assign,
	';': token.Semicolon,
	'(': token.LParen,
	')': token.RParen,
	'+': token.Plus,
	'-': token.Minus,
	'*': token.Star,
	'/': token.Slash,
}

func isASCIILetter(r rune) bool { return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') }

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

// An identifier may start with ñ or Ñ, but the rest only allows ASCII letters
// and digits (quirk R2 in the spec, kept for now).
func isIdentStart(r rune) bool { return isASCIILetter(r) || r == 'ñ' || r == 'Ñ' }

func isIdentPart(r rune) bool { return isASCIILetter(r) || isDigit(r) }

// Tokenize returns the tokens of src, which is line number line of the file.
// It stops at the first error.
func Tokenize(line int, src string) ([]token.Token, error) {
	runes := []rune(src)
	var toks []token.Token

	for i := 0; i < len(runes); {
		r := runes[i]
		pos := token.Pos{Line: line, Column: i + 1}

		switch {
		case unicode.IsSpace(r):
			i++

		case isIdentStart(r):
			start := i
			for i++; i < len(runes) && isIdentPart(runes[i]); i++ {
			}
			toks = append(toks, token.Token{Kind: token.Ident, Lit: string(runes[start:i]), Pos: pos})

		case isDigit(r):
			start := i
			for i < len(runes) && isDigit(runes[i]) {
				i++
			}
			kind := token.Int
			// A real needs digits on both sides of the dot: "1." is an
			// integer followed by a dot.
			if i+1 < len(runes) && runes[i] == '.' && isDigit(runes[i+1]) {
				kind = token.Real
				for i++; i < len(runes) && isDigit(runes[i]); i++ {
				}
			}
			toks = append(toks, token.Token{Kind: kind, Lit: string(runes[start:i]), Pos: pos})

		case r == '"':
			end := i + 1
			for end < len(runes) && runes[end] != '"' {
				end++
			}
			if end == len(runes) {
				return nil, &Error{Pos: pos, Msg: "unterminated text literal"}
			}
			toks = append(toks, token.Token{Kind: token.Text, Lit: string(runes[i+1 : end]), Pos: pos})
			i = end + 1

		default:
			kind, ok := punctuation[r]
			if !ok {
				return nil, &Error{Pos: pos, Msg: fmt.Sprintf("unexpected character %q", r)}
			}
			toks = append(toks, token.Token{Kind: kind, Lit: string(r), Pos: pos})
			i++
		}
	}

	return toks, nil
}
