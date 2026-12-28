package parser

import "fiberscript/src/lexer"

// info of Let keyword
type Let struct {
	Name string
	Value string
}

func ParseLet(l *lexer.Lexer) Let {
	l.NextToken()                      // "let" (skip)
	name := l.NextToken()  // "x"
	l.NextToken()                      // "=" (skip)
	value := l.NextToken() // "5"

	return Let{Name: name.Literal, Value: value.Literal}
}
