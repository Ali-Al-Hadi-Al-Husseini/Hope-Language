package interpreter

import (
	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
	position "github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/Position"
)

type Value struct {
	context  *Context
	StartPos *position.Position
	EndPos   *position.Position
}

func (val *Value) IllegalOperation(other Value) *LangErr.LangError {
	return &LangErr.LangError{
		Name:     "RunTimeErros",
		Details:  "Illegal Operation",
		StartPos: val.StartPos,
		EndPos:   other.EndPos,
	}
}
