package interpreter

import (
	"fmt"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/parser"
)

type Function struct {
	Name               string
	BodyNode           parser.Node
	argNames           []string
	should_return_null bool
	// Context            Context
	BaseValue
}

// func (fun *Function) generateContext(parent SymbolTable) {
// 	fun.Context = Context{
// 		Display: fmt.Sprintf("<%s>", fun.Name),
// 		Table: &SymbolTable{
// 			Symbols: make(map[string]Val),
// 			Parent:  &parent,
// 		},
// 	}

// }
func (fun *Function) checkArgs(args []Val) RuntimeResult {
	res := RuntimeResult{}

	if len(args) > len(fun.argNames) {
		return res.failure(&LangErr.LangError{
			StartPos: fun.StartPos,
			EndPos:   fun.EndPos,
			Name:     "RunTimeError",
			Details:  fmt.Sprintf("%d to many arg/s passed into %s", len(args)-len(fun.argNames), fun.Name),
		})
	}
	if len(args) < len(fun.argNames) {
		return res.failure(&LangErr.LangError{
			StartPos: fun.StartPos,
			EndPos:   fun.EndPos,
			Name:     "RunTimeError",
			Details:  fmt.Sprintf("%d missing arg/s passed into %s", len(args)-len(fun.argNames), fun.Name),
		})
	}

	return res.success(&hpNumber{Type: "NULL", value: 0})
}
func (fun *Function) populateArgs(args []Val, context Context) {
	for i, arg := range args {
		context.Table.Set(fun.argNames[i], arg)
	}
}

func (fun *Function) checkAndPopulateArgs(args []Val, context Context) RuntimeResult {
	res := RuntimeResult{}

	res.Register(fun.checkArgs(args))
	if res.ShouldReturn() {
		return res
	}
	fun.populateArgs(args, context)
	return res.success(&hpNumber{Type: "NULL", value: 0})

}
func (fun *Function) Copy() Val {
	copied := Function{
		Name:               fun.Name,
		BodyNode:           fun.BodyNode,
		argNames:           fun.argNames,
		should_return_null: fun.should_return_null,
	}
	// copied.generateContext(*fun.Context.Table.Parent)
	return &copied

}

type builtInFunc struct {
}
