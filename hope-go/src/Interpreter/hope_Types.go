package interpreter

import (
	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
	position "github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/Position"
)

type Val interface {
	add() (Val, error)
	sub() (Val, error)
	mul() (Val, error)
	div() (Val, error)
	pow() (Val, error)
	eq() (Val, error)
	ee() (Val, error)
	ne() (Val, error)
	lt() (Val, error)
	gt() (Val, error)
	lte() (Val, error)
	gte() (Val, error)
	and() (Val, error)
	or() (Val, error)
	not() (Val, error)
	is_true() (bool, error)
}
type Value struct {
	context  *Context
	StartPos *position.Position
	EndPos   *position.Position
}

func (val *Value) add(other Value) (Val, error)l{

}

func (val *Value) IllegalOperation(other Value) *LangErr.LangError {
	return &LangErr.LangError{
		Name:     "RunTimeErros",
		Details:  "Illegal Operation",
		StartPos: val.StartPos,
		EndPos:   other.EndPos,
	}
}
