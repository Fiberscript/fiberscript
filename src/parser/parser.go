package parser

import (
	"fmt"

	"fiberscript/src/lexer"
	"fiberscript/src/token"
)

// statement (Stmt)
type Stmt struct {
	Kind string    //
	Name string
	Value string   // value of variable
}

func ParseProgram(l *lexer.Lexer) ([]Stmt, error) {
	var program []Stmt

	for {
		tok := l.NextToken()

		switch {
		case tok.Type == token.EOF:
			return program, nil
		
		case tok.Type == token.LET:
			name := l.NextToken()
		  eq := l.NextToken()
		  value := l.NextToken()

		  if name.Type != token.IDENT || eq.Type != token.ASSIGN || value.Type != token.INT {
				return nil, fmt.Errorf("syntax error")
			}
			program = append(program, Stmt{Kind: "let", Name: name.Literal, Value: value.Literal})

		case tok.Literal == "println":
	    open := l.NextToken()
		  name := l.NextToken()
		  end := l.NextToken()
		
		  if open.Type != token.LPAREN || name.Type != token.IDENT || end.Type != token.RPAREN {
				return nil, fmt.Errorf("syntax error")
			}
		  program = append(program, Stmt{Kind: "println", Name: name.Literal})

		default:
			return nil, fmt.Errorf("unaccepted token: %q", tok.Literal)
		}
	}
}
