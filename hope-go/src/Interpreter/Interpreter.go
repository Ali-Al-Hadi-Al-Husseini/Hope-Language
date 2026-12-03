package interpreter

import (
	"fmt"
	"strconv"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/parser"
)

var GlobalSymbolTable SymbolTable

type Interpreter struct {
}

func (inter *Interpreter) Visit(node parser.Node, context Context) RuntimeResult {
	var res RuntimeResult

	switch n := node.(type) {
	case *parser.ListNode:
		res = inter.visitListNode(*n, context)
	case *parser.StringNode:
		res = inter.visitStringNode(*n, context)
	case *parser.NumberNode:
		res = inter.visitNumberNode(*n, context)
	case *parser.VarAccessNode:
		res = inter.visitVarAccessNode(*n, context)

	case *parser.VarAssignNode:
		res = inter.visitVarAssignNode(*n, context)
	default:
		return res.failure(&LangErr.LangError{Name: "UnimplmentedError", Details: "Unimplmented"})
	}

	return res
}

func (inter *Interpreter) visitListNode(node parser.ListNode, context Context) RuntimeResult {
	var res RuntimeResult
	elements := make([]Val, len(node.Elements))

	for i, elem := range node.Elements {
		currRes := inter.Visit(elem, context)
		if currRes.Err != nil || currRes.ShouldReturn() {
			return currRes
		}
		elements[i] = currRes.value
	}
	return res.success(&hpList{elements: elements,
		BaseValue: BaseValue{
			context:  &context,
			StartPos: node.StartPos,
			EndPos:   node.EndPos,
		}})
}
func (inter *Interpreter) visitStringNode(node parser.StringNode, context Context) RuntimeResult {
	var res RuntimeResult
	return res.success(
		&hpString{
			value: node.Token.Value,
			BaseValue: BaseValue{
				context:  &context,
				StartPos: node.StartPos,
				EndPos:   node.EndPos,
			},
		},
	)
}

func (inter *Interpreter) visitNumberNode(node parser.NumberNode, context Context) RuntimeResult {

	var res RuntimeResult
	num, _ := strconv.ParseFloat(node.Token.Value, 64)
	return res.success(
		&hpNumber{
			value: num,
			Type:  node.Token.Type,
			BaseValue: BaseValue{
				context:  &context,
				StartPos: node.StartPos,
				EndPos:   node.EndPos,
			},
		},
	)
}

func (inter *Interpreter) visitVarAccessNode(node parser.VarAccessNode, context Context) RuntimeResult {
	var res RuntimeResult
	varName := node.Token.Value
	Value, ok := context.Table.Get(varName)

	if !ok {
		return res.failure(&LangErr.LangError{
			StartPos: node.StartPos,
			EndPos:   node.EndPos,
			Name:     "RunTimeError",
			Details:  fmt.Sprintf("%s is not defined", varName),
		})
	}
	// todo i need to change the contecxt of the value
	// possible solution is to create a set context in val interface
	return res.success(Value)
}
func (inter *Interpreter) visitVarAssignNode(node parser.VarAssignNode, context Context) RuntimeResult {
	var res RuntimeResult
	varName := node.Token.Value
	Value := res.Register(inter.Visit(node.ValueNode, context))

	if res.ShouldReturn() {
		return res
	}
	if !GlobalSymbolTable.Has(varName) {
		return res.failure(&LangErr.LangError{
			StartPos: node.StartPos,
			EndPos:   node.EndPos,
			Name:     "RunTimeError",
			Details:  fmt.Sprintf("Variable %s refernced before assignment", varName),
		})

	}
	GlobalSymbolTable.Set(varName, Value)
	return res.success(Value)
}
