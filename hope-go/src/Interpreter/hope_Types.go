package interpreter

import (
	"fmt"
	"math"
	"strings"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
	position "github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/Position"
)

type Val interface {
	add(other Val) (Val, error)
	sub(other Val) (Val, error)
	mul(other Val) (Val, error)
	div(other Val) (Val, error)
	pow(other Val) (Val, error)
	eq(other Val) (Val, error)
	ee(other Val) (Val, error)
	ne(other Val) (Val, error)
	lt(other Val) (Val, error)
	gt(other Val) (Val, error)
	lte(other Val) (Val, error)
	gte(other Val) (Val, error)
	and(other Val) (Val, error)
	or(other Val) (Val, error)
	mod(other Val) (Val, error)
	not() (Val, error)
	Copy() Val
	isTrue() (bool, error)
	string() string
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
func (val *BaseValue) mod(other Val) (Val, error) {
	return nil, val.IllegalOperation(other)
}
func (val *BaseValue) string() string {
	return "$$$"
}
func (val *BaseValue) not() (Val, error) {
	return nil, &LangErr.LangError{
		Name:     "RunTimeError",
		Details:  "Illegal Operation",
		StartPos: val.StartPos,
	}
}
func (val *BaseValue) isTrue() (bool, error) {
	return false, &LangErr.LangError{
		Name:     "RunTimeError",
		Details:  "Illegal Operation",
		StartPos: val.StartPos,
	}
}

func (val *BaseValue) IllegalOperation(other Val) *LangErr.LangError {
	return &LangErr.LangError{
		Name:     "RunTimeError",
		Details:  "Illegal Operation",
		StartPos: val.StartPos,
		// EndPos:   other.EndPos,
	}
}
func (val *BaseValue) Copy() Val {
	return val
}

// hope string
type hpString struct {
	value string
	BaseValue
}

// / adds to string "abc" + "xyz" = "abcxyz"
func (hps *hpString) add(other Val) (Val, error) {
	rhs, ok := other.(*hpString)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	return &hpString{
		value:     hps.value + rhs.value,
		BaseValue: hps.BaseValue,
	}, nil
}

// calculates  "a" * 3 = "aaa"
func (hps *hpString) mul(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	if hps.value == "" {
		return &hpString{BaseValue: hps.BaseValue}, nil
	}
	var newStr strings.Builder
	for i := 0; i < int(rhs.value); i++ {
		newStr.WriteString(hps.value)
	}

	return &hpString{value: newStr.String(), BaseValue: hps.BaseValue}, nil
}
func (hps *hpString) length() hpNumber {
	return hpNumber{value: float64(len(hps.value))}
}
func (hps *hpString) string() string {
	return "string:" + hps.value
}
func (hps *hpString) Copy() Val {
	if hps == nil {
		return nil
	}
	return &hpString{value: hps.value, BaseValue: hps.BaseValue}
}
func (hps *hpString) isTrue() (bool, error) {
	return hps.value != "", nil
}

// hope Number
type hpNumber struct {
	value float64
	Type  string
	BaseValue
}

func (hps *hpNumber) add(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	numType := "FLOAT"
	if hps.Type == rhs.Type {
		numType = hps.Type
	}

	return &hpNumber{value: rhs.value + hps.value, Type: numType,
		BaseValue: BaseValue{context: hps.context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}
func (hps *hpNumber) sub(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	numType := "FLOAT"
	if hps.Type == rhs.Type {
		numType = hps.Type
	}

	return &hpNumber{value: hps.value - rhs.value, Type: numType,
		BaseValue: BaseValue{context: hps.context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}
func (hps *hpNumber) div(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	if rhs.value == 0 {
		return nil, &LangErr.LangError{Name: "RunTimeError", Details: "Divison By Zero"}
	}
	numType := "FLOAT"

	return &hpNumber{value: hps.value / rhs.value, Type: numType,
		BaseValue: BaseValue{context: hps.context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}
func (hps *hpNumber) mul(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	numType := "FLOAT"
	if hps.Type == rhs.Type {
		numType = hps.Type
	}

	return &hpNumber{value: rhs.value * hps.value, Type: numType,
		BaseValue: BaseValue{context: hps.context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}

func (hps *hpNumber) mod(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	if int(rhs.value) == 0 {
		return nil, &LangErr.LangError{Name: "RunTimeError", Details: "division by zero"}
	}
	return &hpNumber{value: float64(int(hps.value) % int(rhs.value)), Type: "INTEGER",
		BaseValue: BaseValue{context: hps.context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}

func (hps *hpNumber) pow(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	numType := "FLOAT"
	if hps.Type == rhs.Type {
		numType = hps.Type
	}

	return &hpNumber{value: math.Pow(hps.value, rhs.value), Type: numType,
		BaseValue: BaseValue{context: hps.context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}

func (hps *hpNumber) ee(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}

	return &hpNumber{value: boolToNum(hps.value == rhs.value), Type: "BOOL",
		BaseValue: BaseValue{context: hps.context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}
func (hps *hpNumber) ne(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	return &hpNumber{value: boolToNum(hps.value != rhs.value), Type: "BOOL",
		BaseValue: BaseValue{context: hps.context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}
func (hps *hpNumber) lt(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	return &hpNumber{value: boolToNum(hps.value < rhs.value), Type: "BOOL",
		BaseValue: BaseValue{context: hps.context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}

func (hps *hpNumber) lte(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}

	return &hpNumber{value: boolToNum(hps.value <= rhs.value), Type: "BOOL",
		BaseValue: BaseValue{context: hps.context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}
func (hps *hpNumber) gt(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	return &hpNumber{value: boolToNum(hps.value > rhs.value), Type: "BOOL",
		BaseValue: BaseValue{context: hps.context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}

func (hps *hpNumber) gte(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	return &hpNumber{value: boolToNum(hps.value >= rhs.value), Type: "BOOL",
		BaseValue: BaseValue{context: hps.context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}
func (hps *hpNumber) and(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	return &hpNumber{value: boolToNum(numToBool(hps.value) && numToBool(rhs.value)), Type: "BOOL",
		BaseValue: BaseValue{context: hps.context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}
func (hps *hpNumber) or(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	return &hpNumber{value: boolToNum(numToBool(hps.value) || numToBool(rhs.value)), Type: "BOOL",
		BaseValue: BaseValue{context: hps.context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}
func (hps *hpNumber) not() (Val, error) {

	var result float64
	if hps.value >= 1 {
		result = 0
	} else {
		result = 1
	}
	return &hpNumber{value: result, Type: "BOOL",
		BaseValue: BaseValue{context: hps.context,
			StartPos: hps.StartPos,
			EndPos:   hps.EndPos,
		}}, nil
}
func (hps *hpNumber) string() string {
	var resStr string
	switch hps.Type {
	case "":
		resStr = fmt.Sprintf("INTEGER:%d", int(hps.value))
	case "NULL":
		resStr = "<nil>"

	case "BOOL":
		resStr = fmt.Sprintf("BOOL:%t", numToBool(hps.value))
	default:
		resStr = fmt.Sprintf("%s:%d", hps.Type, int(hps.value))

	}

	return resStr
}
func (hps *hpNumber) Copy() Val {
	if hps == nil {
		return nil
	}
	return &hpNumber{value: hps.value, Type: hps.Type, BaseValue: hps.BaseValue}
}

func (hps *hpNumber) isTrue() (bool, error) {
	return hps.value > 0, nil
}

func numToBool(num float64) bool {
	if num <= 0 {
		return false
	}
	return true
}
func boolToNum(cond bool) float64 {
	if cond {
		return float64(1)
	}
	return float64(0)
}

// hope list
type hpList struct {
	elements []Val
	BaseValue
}

func (hps *hpList) string() string {
	if len(hps.elements) == 0 {
		return ""
	}
	if len(hps.elements) == 1 {
		if hps.elements[0] == nil {
			return "<nil>"
		}
		return hps.elements[0].string()
	}
	var resStr = make([]string, len(hps.elements))

	for i, elem := range hps.elements {
		if elem == nil {
			resStr[i] = "<nil>"
		} else {
			resStr[i] = elem.string()
		}
	}
	return fmt.Sprintf("list:%v", resStr)
}

// adding two arrs [1,2] + [7,9] = [1,2,7,9]
func (hps *hpList) add(other Val) (Val, error) {
	rhs, ok := other.(*hpList)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	return &hpList{
		elements:  append(hps.elements, rhs.elements...),
		BaseValue: hps.BaseValue,
	}, nil
}

// adding two arrs [1,2] * 3 = [1,2,1,2,1,1]
func (hps *hpList) mul(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	var newarr []Val
	for i := 1; i < int(rhs.value); i++ {
		newarr = append(newarr, hps.elements...)
	}

	return &hpList{elements: newarr, BaseValue: hps.BaseValue}, nil
}
func (hps *hpList) isTrue() (bool, error) {
	return len(hps.elements) != 0, nil
}
