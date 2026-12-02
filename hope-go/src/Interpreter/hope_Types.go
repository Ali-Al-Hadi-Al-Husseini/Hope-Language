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
	isTrue() (bool, error)
}
type Value struct {
	context  *Context
	StartPos *position.Position
	EndPos   *position.Position
}

func (val *Value) add(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *Value) sub(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *Value) mul(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *Value) div(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *Value) pow(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *Value) eq(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *Value) ee(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *Value) ne(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *Value) lt(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *Value) gt(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *Value) lte(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *Value) gte(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *Value) and(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *Value) or(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *Value) not(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *Value) isTrue(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}

func (val *Value) IllegalOperation(other Val) *LangErr.LangError {
	return &LangErr.LangError{
		Name:     "RunTimeErros",
		Details:  "Illegal Operation",
		StartPos: val.StartPos,
		// EndPos:   other.EndPos,
	}
}
