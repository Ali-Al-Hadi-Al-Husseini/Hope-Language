package interpreter

import (
	"fmt"
	"strings"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
	position "github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/Position"
	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/parser"
)

type hpFunction struct {
	Name               string
	BodyNode           parser.Node
	ArgNames           []string
	Should_return_null bool
	// Context            Context
	BaseValue
}

// func (fun *hpFunction) generateContext(parent SymbolTable) {
// 	fun.Context = Context{
// 		Display: fmt.Sprintf("<%s>", fun.Name),
// 		Table: &SymbolTable{
// 			Symbols: make(map[string]Val),
// 			Parent:  &parent,
// 		},
// 	}

// }
func (fun *hpFunction) checkArgs(args []Val) RuntimeResult {
	res := RuntimeResult{}

	if len(args) > len(fun.ArgNames) {
		return res.failure(&LangErr.LangError{
			StartPos: fun.StartPos,
			EndPos:   fun.EndPos,
			Name:     "RunTimeError",
			Details:  fmt.Sprintf("%d to many arg/s passed into %s", len(args)-len(fun.ArgNames), fun.Name),
		})
	}
	if len(args) < len(fun.ArgNames) {
		return res.failure(&LangErr.LangError{
			StartPos: fun.StartPos,
			EndPos:   fun.EndPos,
			Name:     "RunTimeError",
			Details:  fmt.Sprintf("%d missing arg/s passed into %s", len(args)-len(fun.ArgNames), fun.Name),
		})
	}

	return res.success(&hpNumber{Type: "NULL", Value: 0})
}
func (fun *hpFunction) populateArgs(args []Val, context Context) {
	for i, arg := range args {
		context.Table.Set(fun.ArgNames[i], arg)
	}
}

func (fun *hpFunction) checkAndPopulateArgs(args []Val, context Context) RuntimeResult {
	res := RuntimeResult{}

	res.Register(fun.checkArgs(args))
	if res.ShouldReturn() {
		return res
	}
	fun.populateArgs(args, context)
	return res.success(&hpNumber{Type: "NULL", Value: 0})

}
func (fun *hpFunction) Copy(start, end *position.Position) Val {
	copied := hpFunction{
		Name:               fun.Name,
		BodyNode:           fun.BodyNode,
		ArgNames:           fun.ArgNames,
		Should_return_null: fun.Should_return_null,
		BaseValue:          BaseValue{Context: fun.BaseValue.Context, StartPos: start, EndPos: end},
	}
	// copied.generateContext(*fun.Context.Table.Parent)
	return &copied

}
func (fun *hpFunction) string() string {
	var ArgNames strings.Builder
	for i, arg := range fun.ArgNames {
		ArgNames.WriteString(arg)
		if i != len(fun.ArgNames)-1 {
			ArgNames.WriteString(",")
		}
	}
	return fmt.Sprintf("func:%s(%v)", fun.Name, ArgNames.String())
}

type builtInFunc struct {
	Execute func(args []Val, context Context, startPos, endPos *position.Position) RuntimeResult
	hpFunction
}

func (fun *builtInFunc) Copy(start, end *position.Position) Val {
	newfun := builtInFunc{
		Execute: fun.Execute,
		hpFunction: hpFunction{
			Name:               fun.Name,
			BodyNode:           fun.BodyNode,
			ArgNames:           fun.ArgNames,
			Should_return_null: fun.Should_return_null,
			BaseValue:          BaseValue{Context: fun.BaseValue.Context, StartPos: start, EndPos: end},
		}}
	return &newfun
}
