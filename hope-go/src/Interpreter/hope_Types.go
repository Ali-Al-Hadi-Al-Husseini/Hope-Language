package interpreter

import (
	"fmt"
	"math"
	"strconv"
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
	Copy(start, end *position.Position) Val
	isTrue() (bool, error)
	GetStartPos() *position.Position
	GetEndPos() *position.Position
	string() string
}
type BaseValue struct {
	Context  *Context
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
func (val *BaseValue) GetEndPos() *position.Position {
	return val.EndPos
}
func (val *BaseValue) GetStartPos() *position.Position {
	return val.StartPos
}

func (val *BaseValue) string() string {
	return "$$$"
}
func (val *BaseValue) not() (Val, error) {
	return nil, &LangErr.LangError{
		Name:     "RunTimeError",
		Details:  "Illegal Operation",
		StartPos: val.StartPos,
		EndPos:   val.EndPos,
	}
}
func (val *BaseValue) isTrue() (bool, error) {
	return false, &LangErr.LangError{
		Name:     "RunTimeError",
		Details:  "Illegal Operation",
		StartPos: val.StartPos,
		EndPos:   val.EndPos,
	}
}

func (val *BaseValue) IllegalOperation(other Val) *LangErr.LangError {
	return &LangErr.LangError{
		Name:     "RunTimeError",
		Details:  "Illegal Operation",
		StartPos: other.GetStartPos(),
		EndPos:   other.GetEndPos(),
	}
}
func (val *BaseValue) Copy(start, end *position.Position) Val {
	newVal := BaseValue{Context: val.Context, StartPos: start, EndPos: end}
	return &newVal
}

// hope string
type hpString struct {
	Value string
	BaseValue
}

// / adds to string "abc" + "xyz" = "abcxyz"
func (hps *hpString) add(other Val) (Val, error) {
	rhs, ok := other.(*hpString)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	return &hpString{
		Value:     hps.Value + rhs.Value,
		BaseValue: hps.BaseValue,
	}, nil
}

// calculates  "a" * 3 = "aaa"
func (hps *hpString) mul(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}

	if math.IsNaN(rhs.Value) || math.IsInf(rhs.Value, 0) || rhs.Value < 0 {
		return nil, hps.IllegalOperation(other)
	}
	if math.Trunc(rhs.Value) != rhs.Value {
		return nil, hps.IllegalOperation(other)
	}

	if hps.Value == "" || rhs.Value == 0 {
		return &hpString{BaseValue: hps.BaseValue}, nil
	}

	maxCount := 64 << 10 / len(hps.Value)
	if rhs.Value > float64(maxCount) {
		return nil, hps.IllegalOperation(other)
	}

	count := int(rhs.Value)
	return &hpString{
		Value:     strings.Repeat(hps.Value, count),
		BaseValue: hps.BaseValue,
	}, nil
}
func (hps *hpString) length() hpNumber {
	return hpNumber{Value: float64(len(hps.Value))}
}
func (hps *hpString) string() string {
	return "string:" + hps.Value
}
func (hps *hpString) Copy(start, end *position.Position) Val {
	if hps == nil {
		return nil
	}
	return &hpString{Value: hps.Value, BaseValue: BaseValue{Context: hps.BaseValue.Context, StartPos: start, EndPos: end}}
}
func (hps *hpString) isTrue() (bool, error) {
	return hps.Value != "", nil
}

// hope Number
type hpNumber struct {
	Value float64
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

	return &hpNumber{Value: rhs.Value + hps.Value, Type: numType,
		BaseValue: BaseValue{Context: hps.Context,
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

	return &hpNumber{Value: hps.Value - rhs.Value, Type: numType,
		BaseValue: BaseValue{Context: hps.Context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}
func (hps *hpNumber) div(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	if rhs.Value == 0 {
		return nil, &LangErr.LangError{
			Name:     "RunTimeError",
			Details:  "Divison By Zero",
			StartPos: other.GetStartPos(),
			EndPos:   other.GetEndPos(),
		}
	}
	numType := "FLOAT"

	return &hpNumber{Value: hps.Value / rhs.Value, Type: numType,
		BaseValue: BaseValue{Context: hps.Context,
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

	return &hpNumber{Value: rhs.Value * hps.Value, Type: numType,
		BaseValue: BaseValue{Context: hps.Context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}

func (hps *hpNumber) mod(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	if int(rhs.Value) == 0 {
		return nil, &LangErr.LangError{
			Name:     "RunTimeError",
			Details:  "division by zero",
			StartPos: other.GetStartPos(),
			EndPos:   other.GetEndPos(),
		}
	}
	return &hpNumber{Value: float64(int(hps.Value) % int(rhs.Value)), Type: "INTEGER",
		BaseValue: BaseValue{Context: hps.Context,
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

	return &hpNumber{Value: math.Pow(hps.Value, rhs.Value), Type: numType,
		BaseValue: BaseValue{Context: hps.Context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}

func (hps *hpNumber) ee(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}

	return &hpNumber{Value: boolToNum(hps.Value == rhs.Value), Type: "BOOL",
		BaseValue: BaseValue{Context: hps.Context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}
func (hps *hpNumber) ne(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	return &hpNumber{Value: boolToNum(hps.Value != rhs.Value), Type: "BOOL",
		BaseValue: BaseValue{Context: hps.Context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}
func (hps *hpNumber) lt(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	return &hpNumber{Value: boolToNum(hps.Value < rhs.Value), Type: "BOOL",
		BaseValue: BaseValue{Context: hps.Context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}

func (hps *hpNumber) lte(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}

	return &hpNumber{Value: boolToNum(hps.Value <= rhs.Value), Type: "BOOL",
		BaseValue: BaseValue{Context: hps.Context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}
func (hps *hpNumber) gt(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	return &hpNumber{Value: boolToNum(hps.Value > rhs.Value), Type: "BOOL",
		BaseValue: BaseValue{Context: hps.Context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}

func (hps *hpNumber) gte(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	return &hpNumber{Value: boolToNum(hps.Value >= rhs.Value), Type: "BOOL",
		BaseValue: BaseValue{Context: hps.Context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}
func (hps *hpNumber) and(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	return &hpNumber{Value: boolToNum(numToBool(hps.Value) && numToBool(rhs.Value)), Type: "BOOL",
		BaseValue: BaseValue{Context: hps.Context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}
func (hps *hpNumber) or(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}
	return &hpNumber{Value: boolToNum(numToBool(hps.Value) || numToBool(rhs.Value)), Type: "BOOL",
		BaseValue: BaseValue{Context: hps.Context,
			StartPos: hps.StartPos,
			EndPos:   rhs.EndPos,
		}}, nil
}
func (hps *hpNumber) not() (Val, error) {

	var result float64
	if hps.Value >= 1 {
		result = 0
	} else {
		result = 1
	}
	return &hpNumber{Value: result, Type: "BOOL",
		BaseValue: BaseValue{Context: hps.Context,
			StartPos: hps.StartPos,
			EndPos:   hps.EndPos,
		}}, nil
}
func (hps *hpNumber) string() string {
	var resStr string
	switch hps.Type {
	case "":
		resStr = fmt.Sprintf("INTEGER:%d", int(hps.Value))
	case "NULL":
		resStr = "<nil>"

	case "BOOL":
		resStr = fmt.Sprintf("BOOL:%t", numToBool(hps.Value))
	case "FLOAT":
		resStr = "FLOAT:" + formatFloat(hps.Value)
	default:
		resStr = fmt.Sprintf("%s:%d", hps.Type, int(hps.Value))

	}

	return resStr
}
func formatFloat(f float64) string {
	s := strconv.FormatFloat(f, 'f', 10, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return s
}
func (hps *hpNumber) Copy(start, end *position.Position) Val {
	if hps == nil {
		return nil
	}
	return &hpNumber{Value: hps.Value, Type: hps.Type, BaseValue: BaseValue{Context: hps.BaseValue.Context, StartPos: start, EndPos: end}}
}

func (hps *hpNumber) isTrue() (bool, error) {
	return hps.Value > 0, nil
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
	Elements []Val
	BaseValue
}

func (hps *hpList) string() string {
	if len(hps.Elements) == 0 {
		return ""
	}
	if len(hps.Elements) == 1 {
		if hps.Elements[0] == nil {
			return "<nil>"
		}
		return hps.Elements[0].string()
	}
	var resStr = make([]string, len(hps.Elements))

	for i, elem := range hps.Elements {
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
		Elements:  append(hps.Elements, rhs.Elements...),
		BaseValue: hps.BaseValue,
	}, nil
}

// adding two arrs [1,2] * 3 = [1,2,1,2,1,1]
func (hps *hpList) mul(other Val) (Val, error) {
	rhs, ok := other.(*hpNumber)
	if !ok {
		return nil, hps.IllegalOperation(other)
	}

	if math.IsNaN(rhs.Value) || math.IsInf(rhs.Value, 0) || rhs.Value < 0 {
		return nil, hps.IllegalOperation(other)
	}
	if math.Trunc(rhs.Value) != rhs.Value {
		return nil, hps.IllegalOperation(other)
	}

	if len(hps.Elements) == 0 || rhs.Value == 0 {
		return &hpList{Elements: make([]Val, 0), BaseValue: hps.BaseValue}, nil
	}

	maxCount := 64 << 10 / len(hps.Elements)
	if rhs.Value > float64(maxCount) {
		return nil, hps.IllegalOperation(other)
	}
	var newarr []Val
	for i := 1; i < int(rhs.Value); i++ {
		newarr = append(newarr, hps.Elements...)
	}

	return &hpList{Elements: newarr, BaseValue: hps.BaseValue}, nil
}
func (hps *hpList) isTrue() (bool, error) {
	return len(hps.Elements) != 0, nil
}
