package interpreter

import (
	"fmt"
	"maps"
	"strconv"
	"strings"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
	position "github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/Position"
	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/lexer"
	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/parser"
)

var GlobalConsts = map[string]Val{
	"true":      &hpNumber{Value: 1, Type: "BOOL"},
	"True":      &hpNumber{Value: 1, Type: "BOOL"},
	"False":     &hpNumber{Value: 0, Type: "BOOL"},
	"false":     &hpNumber{Value: 0, Type: "BOOL"},
	"null":      &hpNumber{Value: 0, Type: "NULL"},
	"print":     &builtInFunc{hpFunction: hpFunction{Name: "print"}, Execute: excutePrint},
	"println":   &builtInFunc{hpFunction: hpFunction{Name: "print"}, Execute: excutePrintln},
	"input_num": &builtInFunc{hpFunction: hpFunction{Name: "input_num"}, Execute: execiteInputNum},
}

func CreateInterPreter() Interpreter {
	Table := maps.Clone(GlobalConsts)
	context := Context{Display: "<module>", Table: &SymbolTable{Symbols: Table}}
	return Interpreter{GlobalContext: context, infiniteAllowed: true, recursionLimit: 1000}

}

type Interpreter struct {
	recursionLimit  int
	infiniteAllowed bool
	loopLimit       int
	GlobalContext   Context
}

func (inter *Interpreter) SetRecursionLimit(limit int) {
	inter.recursionLimit = limit
}
func (inter *Interpreter) SetLoopLimit(limit int) {
	inter.loopLimit = limit
	inter.infiniteAllowed = false
}
func (inter *Interpreter) AllowInfiniteLoop() {
	inter.infiniteAllowed = true
}
func (inter *Interpreter) GetLoopLimit() int {
	return inter.loopLimit
}
func (inter *Interpreter) GetRecursionLimit() int {
	return inter.recursionLimit
}

func (inter *Interpreter) Visit(node parser.Node, context Context) RuntimeResult {
	var res RuntimeResult

	switch n := node.(type) {
	case *parser.IfNode:
		res = inter.VisitIfNode(*n, context)
	case *parser.ForNode:
		res = inter.visitForNode(*n, context)
	case *parser.ListNode:
		res = inter.visitListNode(*n, context)
	case *parser.CallNode:
		res = inter.visitCallNode(*n, context)
	case *parser.BreakNode:
		res = inter.visitBreakNode()
	case *parser.ReturnNode:
		res = inter.visitReturnkNode(*n, context)
	case *parser.WhileNode:
		res = inter.visitWhileNode(*n, context)
	case *parser.StringNode:
		res = inter.visitStringNode(*n, context)
	case *parser.NumberNode:
		res = inter.visitNumberNode(*n, context)
	case *parser.FuncDefNode:
		res = inter.visitFuncDefNode(*n, context)
	case *parser.ContinueNode:
		res = inter.visitContinueNode()
	case *parser.VarAccessNode:
		res = inter.visitVarAccessNode(*n, context)
	case *parser.VarAssignNode:
		res = inter.visitVarAssignNode(*n, context)
	case *parser.ListAcssesNode:
		res = inter.visitListAcssesNode(*n, context)
	case *parser.BinOpertaionNode:
		res = inter.visitBinOpertaionNode(*n, context)
	case *parser.UnaryOperationNode:
		res = inter.visitUnaryOperationNode(*n, context)

	default:
		return res.failure(&LangErr.LangError{Name: "UnimplmentedError", Details: "Unimplmented", StartPos: node.GetStartPos(), EndPos: node.GetEndPos()})
	}

	return res
}

func (inter *Interpreter) visitListNode(node parser.ListNode, context Context) RuntimeResult {
	res := RuntimeResult{}

	elements := make([]Val, len(node.Elements))

	for i, elem := range node.Elements {
		currRes := inter.Visit(elem, context)
		if currRes.Err != nil || currRes.ShouldReturn() {
			return currRes
		}
		elements[i] = currRes.Value
	}
	return res.success(&hpList{Elements: elements,
		BaseValue: BaseValue{
			Context:  &context,
			StartPos: node.StartPos,
			EndPos:   node.EndPos,
		}})
}
func (inter *Interpreter) visitStringNode(node parser.StringNode, context Context) RuntimeResult {
	res := RuntimeResult{}

	return res.success(
		&hpString{
			Value: node.Token.Value,
			BaseValue: BaseValue{
				Context:  &context,
				StartPos: node.StartPos,
				EndPos:   node.EndPos,
			},
		},
	)
}

func (inter *Interpreter) visitNumberNode(node parser.NumberNode, context Context) RuntimeResult {

	res := RuntimeResult{}

	num, _ := strconv.ParseFloat(node.Token.Value, 64)
	return res.success(
		&hpNumber{
			Value: num,
			Type:  node.Token.Type,
			BaseValue: BaseValue{
				Context:  &context,
				StartPos: node.StartPos,
				EndPos:   node.EndPos,
			},
		},
	)
}

func (inter *Interpreter) visitVarAccessNode(node parser.VarAccessNode, context Context) RuntimeResult {
	res := RuntimeResult{}

	varName := node.Token.Value
	Value, ok := context.Table.Get(varName)
	if !ok {
		return res.failure(&LangErr.LangError{
			Name:     "RunTimeError",
			Details:  fmt.Sprintf("%s is not defined", varName),
			StartPos: &node.Token.Pos,
			EndPos:   &node.Token.EndPos,
		})
	}

	return res.success(Value.Copy(node.GetStartPos(), node.GetEndPos()))
}
func (inter *Interpreter) visitVarAssignNode(node parser.VarAssignNode, context Context) RuntimeResult {
	res := RuntimeResult{}
	varName := node.NameToken.Value
	Value := res.Register(inter.Visit(node.ValueNode, context))
	if res.ShouldReturn() {
		return res
	}

	if node.OpToken == nil {
		if res.ShouldReturn() {
			return res
		}
		context.Table.Set(varName, Value)
		return res.success(Value)
	}
	varVal, ok := context.Table.Get(varName)
	if !ok {
		return res.failure(&LangErr.LangError{
			Name:     "RunTimeError",
			Details:  fmt.Sprintf("Var %s not declared yet", varName),
			StartPos: &node.NameToken.Pos,
			EndPos:   &node.NameToken.EndPos,
		})
	}
	val, err := performBinOp(*node.OpToken, varVal, Value)
	if err != nil {
		return res.failure(err)
	}
	context.Table.Set(varName, val)
	return res.success(val)

}

func (inter *Interpreter) visitBinOpertaionNode(node parser.BinOpertaionNode, context Context) RuntimeResult {
	res := RuntimeResult{}
	left := res.Register(inter.Visit(node.LeftNode, context))
	if res.ShouldReturn() {
		return res
	}

	right := res.Register(inter.Visit(node.RightNode, context))
	if res.ShouldReturn() {
		return res
	}

	val, err := performBinOp(node.Operation, left, right)

	if err != nil {
		return res.failure(err)
	}
	return res.success(val)
}

func (inter *Interpreter) visitUnaryOperationNode(node parser.UnaryOperationNode, context Context) RuntimeResult {
	res := RuntimeResult{}

	num := res.Register(inter.Visit(node.Node, context))
	if res.ShouldReturn() {
		return res
	}

	if _, ok := num.(*hpNumber); !ok {
		return res.failure(&LangErr.LangError{
			Name:     "RunTimeError",
			Details:  fmt.Sprintf("Invalid operation on %v", node.Node),
			StartPos: node.StartPos,
			EndPos:   node.EndPos,
		})
	}
	if res.ShouldReturn() {
		return res
	}
	var err error

	if node.OpToken.Type == lexer.TOKEN_MINUS && node.Rep%2 != 0 {

		num, err = num.mul(&hpNumber{Value: -1, Type: lexer.TOKEN_INT, BaseValue: BaseValue{StartPos: &node.OpToken.Pos, EndPos: &node.OpToken.EndPos}})
	} else if node.OpToken.Matches(lexer.TOKEN_KEYWORD, "not") && node.Rep%2 != 0 {
		num, err = num.not()

	}
	if err != nil {
		return res.failure(err)
	}

	return res.success(num)
}
func (inter *Interpreter) visitListAcssesNode(node parser.ListAcssesNode, context Context) RuntimeResult {
	res := RuntimeResult{}
	listName := node.Ident
	listVal, ok := context.Table.Get(listName)

	if !ok {
		return res.failure(&LangErr.LangError{
			Name:     "RuntimeError",
			Details:  fmt.Sprintf("%s not decalred yet", listName),
			StartPos: node.StartPos,
			EndPos:   node.EndPos,
		})
	}
	list, ok := listVal.(*hpList)
	if !ok {
		return res.failure(&LangErr.LangError{
			Name:     "RuntimeError",
			Details:  fmt.Sprintf("%s object is not subscriptable", listName),
			StartPos: node.StartPos,
			EndPos:   node.EndPos,
		})
	}
	idx, err := strconv.Atoi(node.Index)
	if err != nil {
		return res.failure(&LangErr.LangError{
			Name:     "RuntimeError",
			Details:  fmt.Sprintf("%s object is not int index ", listName),
			StartPos: node.StartPos,
			EndPos:   node.EndPos,
		})
	}
	if idx >= len(list.Elements) {
		return res.failure(&LangErr.LangError{
			Name:     "RuntimeError",
			Details:  fmt.Sprintf("%d  is out rof range", idx),
			StartPos: node.StartPos,
			EndPos:   node.EndPos,
		})
	}
	return res.success(list.Elements[idx])
}
func (inter *Interpreter) visitForNode(node parser.ForNode, context Context) RuntimeResult {
	res := RuntimeResult{}
	startVal := res.Register(inter.Visit(node.StartValueNode, context))
	if res.ShouldReturn() {
		return res
	}

	start, ok := startVal.(*hpNumber)
	if !ok {
		return res.failure(&LangErr.LangError{
			Name:     "RuntimeError",
			Details:  "Can only use interger as for-loop starting index",
			StartPos: node.StartValueNode.GetStartPos(),
			EndPos:   node.StartValueNode.GetEndPos()})
	}
	if res.ShouldReturn() {
		return res
	}

	endVal := res.Register(inter.Visit(node.EndValueNode, context))
	if res.ShouldReturn() {
		return res
	}

	end, ok := endVal.(*hpNumber)
	if !ok {
		return res.failure(&LangErr.LangError{
			Name:     "RuntimeError",
			Details:  "Can only use interger as for-loop ending index",
			StartPos: node.EndValueNode.GetStartPos(),
			EndPos:   node.EndValueNode.GetEndPos(),
		})
	}
	if res.ShouldReturn() {
		return res
	}
	var skip *hpNumber

	if node.SkipValueNode == nil {
		skip = &hpNumber{Value: 1, Type: lexer.TOKEN_INT, BaseValue: BaseValue{StartPos: node.EndValueNode.GetStartPos(), EndPos: node.EndValueNode.GetEndPos()}}
	} else {
		skipVal := res.Register(inter.Visit(node.SkipValueNode, context))
		if res.ShouldReturn() {
			return res
		}

		skip, ok = skipVal.(*hpNumber)
		if !ok {
			return res.failure(&LangErr.LangError{
				Name:     "RuntimeError",
				Details:  "Can only use interger as for-loop skip value",
				StartPos: node.SkipValueNode.GetStartPos(),
				EndPos:   node.SkipValueNode.GetEndPos(),
			})
		}
	}
	varNameVal := res.Register(inter.Visit(node.VarNameNode, context))
	if res.ShouldReturn() {
		return res
	}

	varName, ok := varNameVal.(*hpString)
	if !ok {
		return res.failure(&LangErr.LangError{
			Name:     "RunTimeError",
			Details:  "Expected chars or symbols",
			StartPos: node.VarNameNode.GetStartPos(),
			EndPos:   node.VarNameNode.GetEndPos(),
		})
	}
	val, ok := context.Table.Get("123LoopLimit")
	// var loopLimitVal hpNumber
	if !ok {
		context.Table.Set("123LoopLimit", &hpNumber{Value: 0})
	} else {
		loopLimitVal, _ := val.(*hpNumber)
		inter.loopLimit -= int(loopLimitVal.Value)
	}

	loopLimit := int64(inter.loopLimit)
	if loopLimit < 0 {
		loopLimit = 0
	}
	limitMag := uint64(loopLimit)

	context.Table.Set(varName.Value, start)
	idxVal := start

	endPointer := int64(end.Value)
	startPointer := int64(idxVal.Value)
	skipVal := int64(skip.Value)

	diff := endPointer - startPointer
	if diff < 0 {
		skipVal = -skipVal
	}

	// Safe magnitude of diff (no overflow on math.MinInt64)
	var diffMag uint64
	if diff < 0 {
		diffMag = uint64(-(diff + 1)) + 1
	} else {
		diffMag = uint64(diff)
	}

	if !inter.infiniteAllowed {
		if diff > 0 && diffMag > limitMag {
			endPointer = startPointer + loopLimit
		} else if diff < 0 && diffMag > limitMag {
			endPointer = startPointer - loopLimit
		}
	}

	// Recompute length from the final clamped range (guarding skipVal == 0)
	var length int64
	if skipVal != 0 {
		span := endPointer - startPointer
		length = span / skipVal
		if length < 0 {
			length = -length
		}
		if uint64(length) > limitMag {
			length = loopLimit
		}
	}
	var values []Val
	used := 0
	for forConditon(startPointer, skipVal, endPointer) {

		currVal := res.Register(inter.Visit(node.BodyNode, context))
		if res.ShouldReturn() && res.ShouldBreak == false && res.ShouldContinue == false {
			return res
		}
		if res.ShouldBreak {
			break
		}
		used += 1
		startPointer += skipVal
		idxVal.Value = float64(startPointer)
		context.Table.Set("123LoopLimit", &hpNumber{Value: float64(used)})
		//loopLimitVal.Value = float64(used)
		if res.ShouldContinue {
			continue
		}

		values = append(values, currVal)
	}
	if node.ShouldReturnNull {
		return res.success(&hpNumber{Type: "NULL", Value: 0, BaseValue: BaseValue{StartPos: node.StartPos, EndPos: node.EndPos}})
	}

	return res.success(&hpList{Elements: values, BaseValue: BaseValue{StartPos: node.StartPos, EndPos: node.EndPos}})
}
func forConditon(curr int64, skip int64, end int64) bool {
	return (skip > 0 && curr < end) || (skip < 0 && curr > end)
}

func (inter *Interpreter) visitWhileNode(node parser.WhileNode, context Context) RuntimeResult {
	res := RuntimeResult{}
	loopLimit := inter.loopLimit
	val, ok := context.Table.Get("123LoopLimit")
	if !ok {
		context.Table.Set("123LoopLimit", &hpNumber{Value: 0})
	} else {
		num, _ := val.(*hpNumber)
		inter.loopLimit -= int(num.Value)
	}

	var values []Val
	counter := 0
	for {
		if !inter.infiniteAllowed && loopLimit < 0 {
			break
		}
		condVal, ok := res.Register(inter.Visit(node.ConditionNode, context)).(*hpNumber)
		if !ok || res.ShouldReturn() {
			return res.failure(&LangErr.LangError{
				Name:     "RunTimeError",
				Details:  "Expected Bool conditon Found ",
				StartPos: node.ConditionNode.GetStartPos(),
				EndPos:   node.ConditionNode.GetEndPos(),
			})
		}
		if condVal.Value != 1 {
			break
		}

		currValue := res.Register(inter.Visit(node.BodyNode, context))
		loopLimit -= 1
		counter += 1
		context.Table.Set("123LoopLimit", &hpNumber{Value: float64(counter)})

		if res.ShouldContinue {
			continue
		}
		if res.ShouldBreak {
			break
		}
		if res.ShouldReturn() {
			return res
		}

		values = append(values, currValue)

	}
	if node.ShouldReturnNull {
		return res.success(&hpNumber{Type: "NULL", BaseValue: BaseValue{EndPos: node.EndPos, StartPos: node.StartPos}})
	}
	return res.success(&hpList{Elements: values, BaseValue: BaseValue{Context: &context, StartPos: node.StartPos, EndPos: node.EndPos}})
}

func (inter *Interpreter) VisitIfNode(node parser.IfNode, context Context) RuntimeResult {
	res := RuntimeResult{}

	for _, ifCase := range node.Cases {
		caseNode, ok := ifCase.(*parser.Case)
		if !ok {
			// most likely doen't it since if  if is not followed by a case pareser produces an error
			return res.failure(&LangErr.LangError{
				Name:     "RunTimeError",
				Details:  "expected case after control-flow",
				StartPos: ifCase.GetStartPos(),
				EndPos:   ifCase.GetEndPos(),
			})
		}

		cond := res.Register(inter.Visit(caseNode.Conditon, context))
		if res.ShouldReturn() {
			return res
		}
		if _, ok := cond.(*hpFunction); ok {
			return res.failure(&LangErr.LangError{
				Name:     "RunTimeError",
				Details:  "Function refernce is not a boolean",
				StartPos: cond.GetStartPos(),
				EndPos:   cond.GetStartPos(),
			})
		}
		condRes, err := cond.isTrue()
		if err != nil {
			return res.failure(err)
		}
		if condRes {
			stmtsRes := res.Register(inter.Visit(caseNode.Stmts, context))
			if res.ShouldReturn() {
				return res
			}
			if caseNode.ShouldReturnNull {
				return res.success(&hpNumber{Type: "NULL", Value: 0, BaseValue: BaseValue{StartPos: stmtsRes.GetStartPos(), EndPos: stmtsRes.GetEndPos()}})
			}
			return res.success(stmtsRes)

		}
	}

	if node.ElseCases != nil {
		caseNode, ok := node.ElseCases.(*parser.Case)
		if !ok {
			// most likely doen't it since if  if is not followed by a case pareser produces an error
			return res.failure(&LangErr.LangError{
				Name:     "RunTimeError",
				Details:  "expected case after control-flow",
				StartPos: node.ElseCases.GetStartPos(),
				EndPos:   node.ElseCases.GetEndPos(),
			})
		}
		elseVal := res.Register(inter.Visit(caseNode.Stmts, context))

		if res.ShouldReturn() {
			return res
		}
		if caseNode.ShouldReturnNull {
			return res.success(&hpNumber{Type: "NULL", Value: 0, BaseValue: BaseValue{StartPos: elseVal.GetStartPos(), EndPos: elseVal.GetEndPos()}})
		}
		return res.success(elseVal)
	}

	return res.success(&hpNumber{Type: "NULL", Value: 0, BaseValue: BaseValue{StartPos: node.GetStartPos(), EndPos: node.GetEndPos()}})
}

func (inter *Interpreter) visitBreakNode() RuntimeResult {
	res := RuntimeResult{}
	res.successBreak()
	return res
}
func (inter *Interpreter) visitContinueNode() RuntimeResult {
	res := RuntimeResult{}
	res.successContinue()
	return res
}
func (inter *Interpreter) visitReturnkNode(node parser.ReturnNode, context Context) RuntimeResult {
	res := RuntimeResult{}
	var returnVal Val
	if node.Node != nil {
		returnVal = res.Register(inter.Visit(node.Node, context))
		if res.ShouldReturn() {
			return res
		}
	} else {
		returnVal = &hpNumber{Type: "NULL", Value: 0, BaseValue: BaseValue{StartPos: node.StartPos, EndPos: node.EndPos}}
	}

	return res.successReturn(returnVal)
}

func (inter *Interpreter) visitFuncDefNode(node parser.FuncDefNode, context Context) RuntimeResult {
	res := RuntimeResult{}
	ArgNames := make([]string, len(node.ArgNameTokens))

	for i, tok := range node.ArgNameTokens {
		ArgNames[i] = tok.Value
	}
	funcVal := hpFunction{
		Name:               node.VarNameToken.Value,
		BodyNode:           node.BodyNode,
		ArgNames:           ArgNames,
		Should_return_null: node.ShouldReturnNull,
		BaseValue:          BaseValue{StartPos: node.StartPos, EndPos: node.EndPos},
	}
	if node.VarNameToken.Value != "" {
		context.Table.Set(node.VarNameToken.Value, &funcVal)
	}

	return res.success(&funcVal)
}

func (inter *Interpreter) visitCallNode(node parser.CallNode, context Context) RuntimeResult {
	res := RuntimeResult{}
	callValue := res.Register(inter.Visit(node.NodeToCall, context))
	if res.ShouldReturn() {
		return res
	}
	varAccs, ok := node.NodeToCall.(*parser.VarAccessNode)
	var funcName string
	if ok && varAccs.Token.Value != "" {
		funcName = varAccs.Token.Value
	}

	argVals := make([]Val, len(node.ArgNodes))
	for i, valNode := range node.ArgNodes {
		argVals[i] = res.Register(inter.Visit(valNode, context))
		if res.Err != nil {
			return res
		}
	}
	var funcVal hpFunction

	switch value := callValue.(type) {
	case *hpFunction:
		funcVal = *value

	case *builtInFunc:
		newVal := value.Execute(argVals, context, node.NodeToCall.GetStartPos(), node.NodeToCall.GetEndPos())
		if newVal.Err != nil {
			return res.failure(newVal.Err)
		}
		return res.success(res.Register(newVal))

	default:
		return res.failure(&LangErr.LangError{
			Name:     "RunTimeError",
			Details:  "Non Function objects are not Callable",
			StartPos: node.NodeToCall.GetStartPos(),
			EndPos:   node.NodeToCall.GetEndPos(),
		})

	}
	newContext := Context{
		Display: fmt.Sprintf("func:%s", funcName),
		Table: &SymbolTable{
			Parent:  context.Table,
			Symbols: make(map[string]Val),
		},
	}
	pos_0 := &position.Position{Idx: 0, Col: 0, Line: 0, File: node.StartPos.File}
	if context.Display == newContext.Display {
		val, ok := context.Table.Get("1!!RecursionLimit")

		if !ok {
			context.Table.Symbols["1!!RecursionLimit"] = &hpNumber{Value: float64(inter.recursionLimit), Type: lexer.TOKEN_INT, BaseValue: BaseValue{StartPos: pos_0, EndPos: pos_0}}
			val = context.Table.Symbols["1!!RecursionLimit"]
		}

		recursionNum, isnum := val.(*hpNumber)
		if !isnum {
			return res.failure(&LangErr.LangError{
				Name:     "RunTimeError",
				Details:  "Recursion Limit is set to None number value",
				StartPos: node.NodeToCall.GetStartPos(),
				EndPos:   node.NodeToCall.GetEndPos()})
		} else if recursionNum.Value <= 0 {
			return res.failure(&LangErr.LangError{
				Name:     "RunTimeError",
				Details:  "Recursion Limit is reached",
				StartPos: node.NodeToCall.GetStartPos(),
				EndPos:   node.NodeToCall.GetEndPos()})
		}
		recursionNum.Value -= 1

	}
	res.Register(funcVal.checkAndPopulateArgs(argVals, newContext))
	if res.ShouldReturn() {
		return res
	}
	retValue := res.Register(inter.Visit(funcVal.BodyNode, newContext))
	if res.ShouldReturn() && res.FuncReturnValue == nil {
		return res
	}
	if retValue == nil {
		retValue = res.FuncReturnValue
	}

	return res.success(retValue)
}

func performBinOp(token lexer.Token, left Val, right Val) (Val, error) {
	if left == nil || right == nil {
		leftStr := "<nil>"
		rightStr := "<nil>"

		if left != nil {
			leftStr = left.string()
		}
		if right != nil {
			rightStr = right.string()
		}
		return nil, &LangErr.LangError{
			Name:     "RunTimeError",
			Details:  fmt.Sprintf("Illegal Operation between %v %v %v", token.Type, leftStr, rightStr),
			StartPos: &token.Pos,
			EndPos:   &token.EndPos,
		}
	}
	var val Val
	var err error

	switch token.Type {
	case lexer.TOKEN_PLUS:
		val, err = left.add(right)
	case lexer.TOKEN_MINUS:
		val, err = left.sub(right)
	case lexer.TOKEN_MUL:
		val, err = left.mul(right)
	case lexer.TOKEN_DIV:
		val, err = left.div(right)
	case lexer.TOKEN_MODULE:
		val, err = left.mod(right)
	case lexer.TOKEN_POW:
		val, err = left.pow(right)
	case lexer.TOKEN_EE:
		val, err = left.ee(right)
	case lexer.TOKEN_NE:
		val, err = left.ne(right)
	case lexer.TOKEN_LT:
		val, err = left.lt(right)
	case lexer.TOKEN_LTE:
		val, err = left.lte(right)
	case lexer.TOKEN_GT:
		val, err = left.gt(right)
	case lexer.TOKEN_GTE:
		val, err = left.gte(right)
	case lexer.TOKEN_KEYWORD:
		switch {
		case token.Matches(lexer.TOKEN_KEYWORD, "and"):
			val, err = left.and(right)
		case token.Matches(lexer.TOKEN_KEYWORD, "or"):
			val, err = left.or(right)

		}

	}
	return val, err
}
func excutePrint(args []Val, context Context, startPos, endPos *position.Position) RuntimeResult {
	res := RuntimeResult{}

	for _, arg := range args {
		argString := arg.string()
		if arg == nil || argString == "<nil>" {
			fmt.Print("<nil>")
			continue
		}
		_, rawVal, found := strings.Cut(argString, ":")
		if !found {
			return res.failure(&LangErr.LangError{Name: "RunTimeError", Details: fmt.Sprintf("%v is not printable", arg), StartPos: startPos, EndPos: endPos})
		}
		fmt.Print(rawVal)

	}
	return res.success(&hpNumber{Value: 0, Type: "NULL", BaseValue: BaseValue{StartPos: startPos, EndPos: endPos}})
}
func excutePrintln(args []Val, context Context, startPos, endPos *position.Position) RuntimeResult {
	res := RuntimeResult{}

	for _, arg := range args {
		argString := arg.string()

		if arg == nil || argString == "<nil>" {
			fmt.Println("<nil>")
			continue
		}
		_, rawVal, found := strings.Cut(argString, ":")
		if !found {
			return res.failure(&LangErr.LangError{Name: "RunTimeError", Details: fmt.Sprintf("%v is not printable", arg), StartPos: startPos, EndPos: endPos})
		}
		fmt.Println(rawVal)
	}
	return res.success(&hpNumber{Value: 0, Type: "NULL", BaseValue: BaseValue{StartPos: startPos, EndPos: endPos}})
}

func execiteInputNum(args []Val, context Context, startPos, endPos *position.Position) RuntimeResult {
	res := RuntimeResult{}

	if len(args) > 1 {
		return res.failure(&LangErr.LangError{Name: "RunTimeError", Details: fmt.Sprintf("expected one argument found %d", len(args)), StartPos: startPos, EndPos: endPos})
	}
	var input float64
	output, ok := args[0].(*hpString)
	if !ok {
		return res.failure(&LangErr.LangError{Name: "RunTimeError", Details: fmt.Sprintf("expected argument to be string found %v", args[0]), StartPos: startPos, EndPos: endPos})
	}
	fmt.Print(output.Value)
	_, err := fmt.Scanln(&input)
	if err != nil {
		return res.failure(&LangErr.LangError{Name: "RunTimeError", Details: "expected int as input invalid input", StartPos: startPos, EndPos: endPos})
	}

	return res.success(&hpNumber{Value: float64(input), Type: "FLOAT"})
}
