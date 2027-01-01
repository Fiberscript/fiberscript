package ast

// a value
type Expr interface{ expr() }

// an instruction: let, println
type Stmt interface{ stmt() }

type Literal struct{ Type, Value string }
type Ident struct{ Name string }
type Binary struct {
	Op          string
	Left, Right Expr
}

type Let struct {
	Name, Type string
	Value      Expr
}
type Println struct{ Value Expr }

func (Literal) expr() {}
func (Ident) expr()   {}
func (Binary) expr()  {}

func (Let) stmt()     {}
func (Println) stmt() {}
