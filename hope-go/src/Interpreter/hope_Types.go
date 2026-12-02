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
type BaseValue struct {
	context  *Context
	StartPos *position.Position
	EndPos   *position.Position
}

func (val *BaseValue) add(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *BaseValue) sub(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *BaseValue) mul(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *BaseValue) div(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *BaseValue) pow(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *BaseValue) eq(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *BaseValue) ee(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *BaseValue) ne(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *BaseValue) lt(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *BaseValue) gt(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *BaseValue) lte(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *BaseValue) gte(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *BaseValue) and(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *BaseValue) or(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *BaseValue) not(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *BaseValue) isTrue(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}

func (val *BaseValue) IllegalOperation(other Val) *LangErr.LangError {
	return &LangErr.LangError{
		Name:     "RunTimeErros",
		Details:  "Illegal Operation",
		StartPos: val.StartPos,
		// EndPos:   other.EndPos,
	}
}

// hope string
type hpString struct {
	value string
	BaseValue
}

// hope Number
type hpNumber struct {
	value float64
	BaseValue
}

// hope list
type hpList struct {
	elements []Val
	BaseValue
}
