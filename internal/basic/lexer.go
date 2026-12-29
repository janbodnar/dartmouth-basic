package basic

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type tokenKind int

const (
	eol tokenKind = iota
	invalid
	identifier
	number
	label
	letKeyword
	printKeyword
	endKeyword
	goKeyword
	gotoKeyword
	gosubKeyword
	returnKeyword
	ifKeyword
	thenKeyword
	forKeyword
	toKeyword
	stepKeyword
	nextKeyword
	readKeyword
	dataKeyword
	defKeyword
	dimKeyword
	remKeyword
	equal
	relation
	comma
	leftParen
	rightParen
	plus
	minus
	times
	divide
	power
)

type token struct {
	kind   tokenKind
	text   string
	column int
}

type lexer struct {
	line string
	next int
}

func (lx *lexer) scan() token {
	start := lx.skipSpace(lx.next)
	lx.next = start
	tok := token{column: start + 1}
	if start == len(lx.line) {
		return tok
	}

	char := lx.line[start]
	switch {
	case isLetter(char):
		lx.next++
		for lx.next < len(lx.line) && (isLetter(lx.line[lx.next]) || isDigit(lx.line[lx.next])) {
			lx.next++
		}
		tok.text = strings.ToUpper(lx.line[start:lx.next])
		switch tok.text {
		case "LET":
			tok.kind = letKeyword
		case "PRINT":
			tok.kind = printKeyword
		case "END":
			tok.kind = endKeyword
		case "GO":
			tok.kind = goKeyword
		case "GOTO":
			tok.kind = gotoKeyword
		case "GOSUB":
			tok.kind = gosubKeyword
		case "RETURN":
			tok.kind = returnKeyword
		case "IF":
			tok.kind = ifKeyword
		case "THEN":
			tok.kind = thenKeyword
		case "FOR":
			tok.kind = forKeyword
		case "TO":
			tok.kind = toKeyword
		case "STEP":
			tok.kind = stepKeyword
		case "NEXT":
			tok.kind = nextKeyword
		case "READ":
			tok.kind = readKeyword
		case "DATA":
			tok.kind = dataKeyword
		case "DEF":
			tok.kind = defKeyword
		case "DIM":
			tok.kind = dimKeyword
		case "REM":
			tok.kind = remKeyword
		default:
			tok.kind = identifier
		}
	case isDigit(char) || char == '.':
		tok.kind, tok.text = lx.scanNumber()
	case char == '"':
		end := strings.IndexByte(lx.line[start+1:], '"')
		if end < 0 {
			tok.kind, tok.text = invalid, "unterminated quoted label"
			return tok
		}
		lx.next = start + end + 2
		tok.kind, tok.text = label, lx.line[start+1:lx.next-1]
		if !utf8.ValidString(tok.text) {
			tok.kind, tok.text = invalid, "quoted label is not valid UTF-8"
		}
	default:
		char, size := utf8.DecodeRuneInString(lx.line[start:])
		lx.next += size
		tok.text = string(char)
		switch char {
		case '=':
			tok.kind = equal
		case '<', '>':
			tok.kind = relation
			if lx.next < len(lx.line) {
				next := lx.line[lx.next]
				if next == '=' || char == '<' && next == '>' {
					lx.next++
					tok.text = lx.line[start:lx.next]
				}
			}
		case '≤':
			tok.kind, tok.text = relation, "<="
		case '≥':
			tok.kind, tok.text = relation, ">="
		case '≠':
			tok.kind, tok.text = relation, "<>"
		case ',':
			tok.kind = comma
		case '(':
			tok.kind = leftParen
		case ')':
			tok.kind = rightParen
		case '+':
			tok.kind = plus
		case '-':
			tok.kind = minus
		case '*':
			tok.kind = times
		case '/':
			tok.kind = divide
		case '^', '↑':
			tok.kind, tok.text = power, "^"
		default:
			tok.kind, tok.text = invalid, fmt.Sprintf("unexpected character %q", char)
		}
	}
	return tok
}

func (lx *lexer) scanNumber() (tokenKind, string) {
	start := lx.next
	lx.next = lx.skipDigits(start)
	digits := lx.next - start
	if lx.next < len(lx.line) && lx.line[lx.next] == '.' {
		fraction := lx.next + 1
		lx.next = lx.skipDigits(fraction)
		digits += lx.next - fraction
	}
	if digits == 0 {
		return invalid, "expected a digit in numeric literal"
	}
	if digits > 9 {
		return invalid, "numeric literal has more than 9 significand digits"
	}
	literal := lx.line[start:lx.next]

	exponent := lx.skipSpace(lx.next)
	if exponent == len(lx.line) || (lx.line[exponent] != 'E' && lx.line[exponent] != 'e') {
		return number, literal
	}
	literal += "E"
	start = lx.skipSpace(exponent + 1)
	if start < len(lx.line) && (lx.line[start] == '+' || lx.line[start] == '-') {
		literal += lx.line[start : start+1]
		start = lx.skipSpace(start + 1)
	}
	lx.next = lx.skipDigits(start)
	if lx.next == start {
		return invalid, "expected exponent digits after E"
	}
	return number, literal + lx.line[start:lx.next]
}

func (lx *lexer) skipSpace(start int) int {
	for start < len(lx.line) && (lx.line[start] == ' ' || lx.line[start] == '\t') {
		start++
	}
	return start
}

func (lx *lexer) skipDigits(start int) int {
	for start < len(lx.line) && isDigit(lx.line[start]) {
		start++
	}
	return start
}

func isDigit(char byte) bool {
	return char >= '0' && char <= '9'
}

func isLetter(char byte) bool {
	return char >= 'A' && char <= 'Z' || char >= 'a' && char <= 'z'
}
