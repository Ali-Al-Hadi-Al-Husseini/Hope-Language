package interpreter

import (
	"strconv"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/parser"
)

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
