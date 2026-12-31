package parser

import (
	"fmt"

	LangErr "github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
	position "github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/Position"
	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/lexer"
)

// Parser is a recursive descent parser over the lexer's tokens
type Parser struct {
	Tokens    []lexer.Token
	idx       int
	currToken lexer.Token
}

// CreateParser returns a Parser positioned on the first token.
func CreateParser(tokens []lexer.Token) Parser {
	par := Parser{Tokens: tokens, idx: -1}
	par.advance()
	return par
}

// advance moves to the next token, staying on the last one at the end
func (par *Parser) advance() lexer.Token {
	par.idx += 1
	if par.idx >= 0 && par.idx < len(par.Tokens) {
		par.currToken = par.Tokens[par.idx]
	}
	return par.currToken
}

// peekNext returns the next token without consuming it
func (par *Parser) peekNext() lexer.Token {
	newIdx := par.idx + 1
	if newIdx < len(par.Tokens)-1 {
		return par.Tokens[newIdx]
	}
	return par.Tokens[len(par.Tokens)-1]
}

// RegisterAdvancement consumes a token and counts it in res
func (par *Parser) RegisterAdvancement(res *ParserResult) {
	res.RegisterAdvancement()
	par.advance()
}

// reverse rewinds by amount tokens, used for backtracking
func (par *Parser) reverse(amount int) lexer.Token {
	par.idx -= amount
	if par.idx >= 0 && par.idx < len(par.Tokens) {
		par.currToken = par.Tokens[par.idx]
	}
	return par.currToken
}

// Parse parses the whole program and fails if any tokens are left over
func (par *Parser) Parse() ParserResult {
	result := par.GetStatments()
	if result.Err == nil && par.currToken.Type != lexer.TOKEN_EOF {
		return *result.Failure(&LangErr.LangError{
			Name:     "InvalidSyntaxErorr",
			Details:  "Expected  '+', '-', '*' , '/'  or any other operation",
			StartPos: &par.currToken.Pos,
			EndPos:   &par.currToken.Pos,
		})
	}

	return result
}

// GetStatments: statements separated by newlines, returned as a ListNode.
func (par *Parser) GetStatments() ParserResult {
	res := ParserResult{}
	stmts := []Node{}
	startPos := par.currToken.Pos

	// advanced on all \n or ;
	for par.currToken.Type == lexer.TOKEN_NEWLINE {
		par.RegisterAdvancement(&res)
	}

	statement := res.Register(par.statement())
	if res.Err != nil {
		return res
	}
	stmts = append(stmts, statement)
	moreStatements := true

	// check for other statments and appends it to the stmts list
	for true {
		newLineCount := 0
		for par.currToken.Type == lexer.TOKEN_NEWLINE {
			par.RegisterAdvancement(&res)
			newLineCount += 1
		}

		if newLineCount == 0 {
			moreStatements = false
		}

		if !moreStatements {
			break
		}
		res.advanceCount = 0
		statement, err := res.TryRegister(par.statement())
		if err != nil {
			statement = nil
		}
		if statement == nil {
			par.reverse(res.reverseCount)
			moreStatements = false
			continue
		}
		stmts = append(stmts, statement)
	}
	return *res.Succses(&ListNode{
		Elements: stmts,
		BaseNode: BaseNode{
			StartPos: &startPos,
			EndPos:   &par.currToken.Pos,
		},
	})

}

// statement: "return" [expr] | "continue" | "break" | expr
// checks if we have a statment return, continue or  break
// if there is no stament then it  checks if an   expression exists
func (par *Parser) statement() ParserResult {
	res := ParserResult{}
	startPos := par.currToken.Pos

	if par.currToken.Matches(lexer.TOKEN_KEYWORD, "return") {
		par.RegisterAdvancement(&res)
		res.reverseCount = 0
		expr, err := res.TryRegister(par.Expression())
		if err != nil {
			par.reverse(res.reverseCount)
		}
		return *res.Succses(&ReturnNode{
			Node:     expr,
			BaseNode: BaseNode{StartPos: &startPos, EndPos: &par.currToken.EndPos},
		})
	}
	if par.currToken.Matches(lexer.TOKEN_KEYWORD, "continue") {
		par.RegisterAdvancement(&res)

		return *res.Succses(&ContinueNode{
			BaseNode: BaseNode{StartPos: &startPos, EndPos: &par.currToken.EndPos},
		})
	}
	if par.currToken.Matches(lexer.TOKEN_KEYWORD, "break") {
		par.RegisterAdvancement(&res)

		return *res.Succses(&BreakNode{
			BaseNode: BaseNode{StartPos: &startPos, EndPos: &par.currToken.EndPos},
		})
	}

	expr := res.Register(par.Expression())
	if res.Err != nil {
		return *res.Failure(res.Err)
	}
	return *res.Succses(expr)
}

// Expression: "let" IDENT "=" expr | comparison {("and" | "or") comparison}
// checks for a keyword let and create var assign node
// if keyword let doesn't exist it check for a binay operation
func (par *Parser) Expression() ParserResult {
	res := ParserResult{}

	// advanced on all \n or ;
	for par.currToken.Type == lexer.TOKEN_NEWLINE {
		par.RegisterAdvancement(&res)
	}

	if par.currToken.Matches(lexer.TOKEN_KEYWORD, "let") {
		par.RegisterAdvancement(&res)

		if par.currToken.Type != lexer.TOKEN_IDENTIFIER {
			return *res.Failure(&LangErr.LangError{
				Name:     "InvalidSyntaxErorr",
				Details:  fmt.Sprintf("Expected identifier found %s '%s'", par.currToken.Type, par.currToken.Value),
				StartPos: &par.currToken.Pos,
				EndPos:   &par.currToken.EndPos,
			})
		}

		varName := par.currToken
		par.RegisterAdvancement(&res)

		if par.currToken.Type != lexer.TOKEN_EQ {
			return *res.Failure(&LangErr.LangError{
				Name:     "InvalidSyntaxErorr",
				Details:  fmt.Sprintf("Expected '=' found %s '%s'", par.currToken.Type, par.currToken.Value),
				StartPos: &par.currToken.Pos,
				EndPos:   &par.currToken.EndPos,
			})
		}

		par.RegisterAdvancement(&res)
		expr := res.Register(par.Expression())

		if res.Err != nil {
			return res
		}
		return *res.Succses(&VarAssignNode{
			NameToken: varName,
			ValueNode: expr,
			BaseNode:  BaseNode{StartPos: &varName.Pos, EndPos: expr.GetEndPos()},
		})
	}

	node := res.Register(par.BinOperation(par.ComparisonExpression, []string{"and", "or"}))
	if res.Err != nil {
		return *res.Failure(res.Err)
		// &LangErr.LangError{
		// 	Name:     "InvalidSyntaxErorr",
		// 	Details:  "Expected 'let', int, float, identifier, '+', '-' or '(' ",
		// 	StartPos: &par.currToken.Pos,
		// 	EndPos:   &par.currToken.EndPos,
		// }
	}
	return *res.Succses(node)
}

// BinOperation parses a left-associative chain of operationFunc operands
// joined by any of the given operators (token types or keywords).
// Parses left anf if there is a operation token then parses right and create a BinOpertaionNode
func (par *Parser) BinOperation(operationFunc func() ParserResult, operations []string) ParserResult {
	res := ParserResult{}
	left := res.Register(operationFunc())
	if res.Err != nil {
		return res
	}

	// check for currToken against the provided list of  operations
	for {
		matched := false

		for _, op := range operations {
			if par.currToken.Type == "KEYWORD" {
				if par.currToken.Value == op {
					matched = true
					break
				}

			} else if par.currToken.Type == op {
				matched = true
				break
			}
		}
		if !matched {
			break
		}
		opToken := par.currToken
		par.RegisterAdvancement(&res)
		right := res.Register(operationFunc())
		if res.Err != nil {
			return res
		}
		_, ok1 := right.(*FuncDefNode)
		if _, ok := left.(*FuncDefNode); ok || ok1 {
			return *res.Failure(&LangErr.LangError{Name: "RunTimeError", Details: fmt.Sprintf("Can't perfrom binay operation on type %v", left), StartPos: left.GetStartPos(), EndPos: left.GetEndPos()})
		}
		left = &BinOpertaionNode{
			LeftNode:  left,
			RightNode: right,
			Operation: opToken,
			BaseNode:  BaseNode{StartPos: left.GetStartPos(), EndPos: right.GetEndPos()},
		}
	}
	// return left by it self if there is no opreation from current operation list
	return *res.Succses(left)
}

// ComparisonExpression: handles logical negation and comparisons:
// "not" comparison | arithmetic {("==" | "!=" | "<" | ">" | "<=" | ">=") arithmetic}
// passes to binOperation operation func as ArithmeticExpression
// and comparison operation as operation list
func (par *Parser) ComparisonExpression() ParserResult {
	// res := ParserResult{}

	// if par.currToken.Matches(lexer.TOKEN_KEYWORD, "not") {
	// 	opToken := par.currToken
	// 	par.RegisterAdvancement(&res)
	// 	node := res.Register((par.ComparisonExpression()))
	// 	if res.Err != nil {
	// 		return res
	// 	}
	// 	// check if parsed node is also a UnaryOperationNode
	// 	// and also check if it has same operation as the current operation
	// 	// to merge them into one UnaryOperationNode adn increment it by one
	// 	factorNode, isUnary := node.(*UnaryOperationNode)
	// 	if isUnary && factorNode.OpToken.Type == opToken.Type {
	// 		factorNode.Rep += 1
	// 		return *res.Succses(factorNode)
	// 	}
	// 	return *res.Succses(&UnaryOperationNode{
	// 		OpToken:  opToken,
	// 		Node:     node,
	// 		Rep:      1,
	// 		BaseNode: BaseNode{StartPos: &opToken.Pos, EndPos: node.GetStartPos()},
	// 	})

	// }
	// node := res.Register()
	// if res.Err != nil {
	// 	return *res.Failure(res.Err)
	// 	// &LangErr.LangError{
	// 	// 	Name:     "InvalidSyntaxErorr",
	// 	// 	Details:  "Expected int, float, identifier, keyword, function call, '+', '-' , '(' , '[' or 'not' ",
	// 	// 	StartPos: &par.currToken.Pos,
	// 	// 	EndPos:   &par.currToken.EndPos,
	// 	// }
	// }
	return par.BinOperation(par.ArithmeticExpression, []string{lexer.TOKEN_EE, lexer.TOKEN_NE, lexer.TOKEN_LT, lexer.TOKEN_GT, lexer.TOKEN_GTE, lexer.TOKEN_LTE})
}

// ArithmeticExpression: passes to binOperation operation func  as term
// and + or -  operation as operation list
func (par *Parser) ArithmeticExpression() ParserResult {
	return par.BinOperation(par.Term, []string{lexer.TOKEN_PLUS, lexer.TOKEN_MINUS})
}

// Factor: term {("+" | "-") term}
// checks if currToken  is one of unaryoperations tokens
// and assembles the unaryOperationNode
func (par *Parser) Factor() ParserResult {
	res := ParserResult{}
	token := par.currToken

	isPlusOrMinus := par.currToken.Type == lexer.TOKEN_PLUS || par.currToken.Type == lexer.TOKEN_MINUS
	isNot := par.currToken.Type == lexer.TOKEN_NOT || par.currToken.Matches(lexer.TOKEN_KEYWORD, "not")
	isUnaryOp := isPlusOrMinus || isNot

	// check if parsed node is also a UnaryOperationNode
	// and also check if it has same operation as the current operation
	// to merge them into one UnaryOperationNode adn increment it by one
	if isUnaryOp {
		par.RegisterAdvancement(&res)
		factor := res.Register(par.Factor())
		if res.Err != nil {
			return res
		}
		factorNode, isUnary := factor.(*UnaryOperationNode)
		if isUnary && factorNode.OpToken.Type == token.Type {

			switch factorNode.OpToken.Type {
			// not adding when plus since ++ = +
			// it doesnt effect the result
			case lexer.TOKEN_PLUS:
				return *res.Succses(factor)
			case lexer.TOKEN_MINUS:
				factorNode.Rep += 1
				return *res.Succses(factorNode)
			default:
				if factorNode.OpToken.Type == lexer.TOKEN_NOT || factorNode.OpToken.Matches(lexer.TOKEN_KEYWORD, "not") {
					factorNode.Rep += 1
					return *res.Succses(factorNode)
				}

			}
		}
		return *res.Succses(
			&UnaryOperationNode{
				Rep:      1,
				OpToken:  token,
				Node:     factor,
				BaseNode: BaseNode{StartPos: &token.Pos, EndPos: factor.GetEndPos()},
			})
	}

	return par.Call()
}

// Term: factor {("*" | "/" | "%" | "^") factor}
// handles binaryOperation with operation token of multiplication, division ,module and powers
func (par *Parser) Term() ParserResult {
	return par.BinOperation(par.Factor, []string{lexer.TOKEN_MUL, lexer.TOKEN_DIV, lexer.TOKEN_MODULE, lexer.TOKEN_POW})

}

// func (par *Parser) Power() ParserResult {
// 	res := ParserResult{}
// 	left := res.Register(par.Call())
// 	if res.Err != nil {
// 		return res
// 	}

// 	if par.currToken.Type == lexer.TOKEN_POW {

// 		opToken := par.currToken
// 		par.RegisterAdvancement(&res)
// 		right := res.Register(par.Factor())
// 		if res.Err != nil {
// 			return res
// 		}
// 		_, ok1 := right.(*FuncDefNode)
// 		if _, ok := left.(*FuncDefNode); ok || ok1 {
// 			return *res.Failure(&LangErr.LangError{Name: "RunTimeError", Details: fmt.Sprintf("Can't perfrom binay operation on type %v", left), StartPos: left.GetStartPos(), EndPos: left.GetEndPos()})
// 		}
// 		left = &BinOpertaionNode{
// 			LeftNode:  left,
// 			RightNode: right,
// 			Operation: opToken,
// 			BaseNode:  BaseNode{StartPos: left.GetStartPos(), EndPos: right.GetEndPos()},
// 		}
// 	}

// 	return *res.Succses(left)
// }

// atom
// Most parses an atom: a literal, list, parenthesized expression,
// identifier (with assignment or indexing), if, while, for or func.
func (par *Parser) Most() ParserResult {
	res := ParserResult{}
	token := par.currToken

	switch token.Type {
	case lexer.TOKEN_FLOAT, lexer.TOKEN_INT:
		par.RegisterAdvancement(&res)
		return *res.Succses(&NumberNode{BaseNode: BaseNode{
			Name:     "NumberNode",
			Token:    &token,
			StartPos: &token.Pos,
			EndPos:   &token.EndPos,
		},
		})

	case lexer.TOKEN_STRING:
		par.RegisterAdvancement(&res)
		return *res.Succses(&StringNode{
			BaseNode: BaseNode{
				Name:     "StringNode",
				Token:    &token,
				StartPos: &token.Pos,
				EndPos:   &token.EndPos,
			}})

	case lexer.TOKEN_LSQUARE:
		expr := res.Register(par.ListExpression())
		if res.Err != nil {
			return res
		}
		return *res.Succses(expr)

	case lexer.TOKEN_LPAREN:
		par.RegisterAdvancement(&res)
		expr := res.Register(par.Expression())
		if res.Err != nil {
			return res
		}

		if par.currToken.Type == lexer.TOKEN_RPARENT {
			par.RegisterAdvancement(&res)
			return *res.Succses(expr)
		} else {
			return *res.Failure(&LangErr.LangError{
				Name:     "InvalidSyntaxErorr",
				Details:  "Expected ')' ",
				StartPos: &par.currToken.Pos,
				EndPos:   &par.currToken.EndPos,
			})
		}

	// identifier has mutiple cases handles by the inside sswitch case
	case lexer.TOKEN_IDENTIFIER:
		par.RegisterAdvancement(&res)
		identifierTok := token
		identifier := token.Value

		switch par.currToken.Type {
		case lexer.TOKEN_PLUS, lexer.TOKEN_DIV, lexer.TOKEN_MODULE, lexer.TOKEN_MINUS, lexer.TOKEN_POW, lexer.TOKEN_MUL:
			opTok := par.currToken

			if par.peekNext().Type == lexer.TOKEN_EQ {
				par.RegisterAdvancement(&res)
				par.RegisterAdvancement(&res)
				newValue := res.Register(par.Expression())
				if res.Err != nil {
					return res
				}
				return *res.Succses(&VarAssignNode{
					NameToken: token,
					ValueNode: newValue,
					OpToken:   &opTok,
					BaseNode:  BaseNode{StartPos: &identifierTok.Pos, EndPos: newValue.GetEndPos()},
				})

			}

		case lexer.TOKEN_EQ:
			par.RegisterAdvancement(&res)

			newValue := res.Register(par.Expression())
			if res.Err != nil {
				return res
			}
			return *res.Succses(&VarAssignNode{
				NameToken: token,
				ValueNode: newValue,
				BaseNode:  BaseNode{StartPos: &token.Pos, EndPos: newValue.GetEndPos()},
			})
		case lexer.TOKEN_LSQUARE:
			par.RegisterAdvancement(&res)

			if par.currToken.Type == lexer.TOKEN_INT || par.currToken.Type == lexer.TOKEN_IDENTIFIER {
				index := par.currToken
				par.RegisterAdvancement(&res)

				if par.currToken.Type != lexer.TOKEN_RSQUARE {
					return *res.Failure(&LangErr.LangError{
						Name:     "InvalidSyntaxErorr",
						Details:  fmt.Sprintf("Expected ']' after index %s", index.Value),
						StartPos: &par.currToken.Pos,
						EndPos:   &par.currToken.EndPos,
					})
				}

				endPos := par.currToken.EndPos
				par.RegisterAdvancement(&res)
				return *res.Succses(&ListAcssesNode{
					Ident: identifier,
					Index: index.Value,
					BaseNode: BaseNode{
						StartPos: &token.Pos,
						EndPos:   &endPos,
					},
				})
			} else {

				return *res.Failure(&LangErr.LangError{
					Name:     "InvalidSyntaxErorr",
					Details:  "Expected index (integer or identifier) after [ ",
					StartPos: &par.currToken.Pos,
					EndPos:   &par.currToken.EndPos,
				})
			}
		}

		return *res.Succses(&VarAccessNode{
			BaseNode: BaseNode{
				Name:     "VarAccessNode",
				Token:    &identifierTok,
				StartPos: &identifierTok.Pos,
				EndPos:   &identifierTok.EndPos,
			},
		})

	// handles if, while, for and func expresions
	default:
		switch {
		case token.Matches(lexer.TOKEN_KEYWORD, "if"):
			expr := res.Register(par.IfExpression(&token.Pos))
			if res.Err != nil {
				return res
			}
			return *res.Succses(expr)

		case token.Matches(lexer.TOKEN_KEYWORD, "while"):
			expr := res.Register(par.WhileExpression())
			if res.Err != nil {
				return res
			}
			return *res.Succses(expr)
		case token.Matches(lexer.TOKEN_KEYWORD, "for"):
			expr := res.Register(par.ForExpression())
			if res.Err != nil {
				return res
			}
			return *res.Succses(expr)
		case token.Matches(lexer.TOKEN_KEYWORD, "func"):
			expr := res.Register(par.FuncExpression())
			if res.Err != nil {
				return res
			}
			return *res.Succses(expr)

		}

	}
	return *res.Failure(&LangErr.LangError{
		Name:     "InvalidSyntaxErorr",
		Details:  "Expected int, float, identifier, '+', '-' , '('  or '[' ",
		StartPos: &token.Pos,
		EndPos:   &token.EndPos,
	})
}

// Call: atom ["(" [expr {"," expr}] ")"]
// handles function calls  nodes
func (par *Parser) Call() ParserResult {
	res := ParserResult{}
	most := res.Register(par.Most())
	if res.Err != nil {
		return res
	}

	if par.currToken.Type == lexer.TOKEN_LPAREN {
		startPos := par.currToken.Pos
		par.RegisterAdvancement(&res)
		var arguments []Node

		// handles if function calls have no argument
		if par.currToken.Type == lexer.TOKEN_RPARENT {
			par.RegisterAdvancement(&res)
		} else {
			// parses first arugment in the call node
			arguments = append(arguments, res.Register(par.Expression()))
			if res.Err != nil {
				return res
			}

			//checks if comma exist then parses 2 or more arguments
			for par.currToken.Type == lexer.TOKEN_COMMA {
				par.RegisterAdvancement(&res)
				arguments = append(arguments, res.Register(par.Expression()))
				if res.Err != nil {
					return res
				}

			}
			if par.currToken.Type != lexer.TOKEN_RPARENT {
				return *res.Failure(&LangErr.LangError{
					Name:     "InvalidSyntaxErorr",
					Details:  "Expected ',' or ')'",
					StartPos: &startPos,
					EndPos:   &par.currToken.Pos,
				})
			}
			par.RegisterAdvancement(&res)
			varAcs, ok := most.(*VarAccessNode)
			if !ok {
				return *res.Failure(&LangErr.LangError{
					Name:     "InvalidSyntax",
					Details:  fmt.Sprintf("%v is not callable", most),
					StartPos: most.GetStartPos(),
					EndPos:   &par.currToken.EndPos,
				})
			}
			return *res.Succses(&CallNode{
				NodeToCall: varAcs,
				ArgNodes:   arguments,
				BaseNode:   BaseNode{StartPos: most.GetStartPos(), EndPos: &par.currToken.Pos},
			})

		}
	}

	return *res.Succses(most)
}

// IfElifMaker parses an "if" or "elif" branch and any branches after it.
func (par *Parser) IfElifMaker(keyword string) ParserResult {
	res := ParserResult{}
	var cntrl ControlFlow

	// if !par.currToken.Matches(lexer.TOKEN_KEYWORD, keyword) {
	// 	return *res.Failure(&LangErr.LangError{
	// 		Name:     "InvalidSyntaxErorr",
	// 		Details:  fmt.Sprintf("Expected %s", keyword),
	// 		StartPos: &par.currToken.Pos,
	// 		EndPos:   &par.currToken.EndPos,
	// 	})
	// }
	startpos := par.currToken.Pos
	cntrl.StartPos = &startpos

	// parses condition node
	par.RegisterAdvancement(&res)
	condToken := par.currToken
	condition := res.Register(par.Expression())
	if res.Err != nil {
		return res
	}
	if par.currToken.Type != lexer.TOKEN_START {
		return *res.Failure(&LangErr.LangError{
			Name:     "InvalidSyntaxErorr",
			Details:  fmt.Sprintf("Expected '>>' found %s '%s' ", par.currToken.Type, par.currToken.Value),
			StartPos: &par.currToken.Pos,
			EndPos:   &par.currToken.EndPos,
		})
	}
	par.RegisterAdvancement(&res)
	// checks for newline since hope allows one line if expression  "if conditon >> excute" without needing a closing '<<'
	// so if there is a newline then its not a oneliner
	if par.currToken.Type == lexer.TOKEN_NEWLINE {
		par.RegisterAdvancement(&res)

		statments := res.Register(par.GetStatments())
		if res.Err != nil {
			return res
		}
		cntrl.Cases = append(cntrl.Cases, &Case{
			Conditon:         condition,
			Stmts:            statments,
			ShouldReturnNull: false,
			BaseNode: BaseNode{
				Name:     condToken.Type,
				Token:    &condToken,
				StartPos: &startpos,
				EndPos:   &par.currToken.EndPos,
			},
		})
		if par.currToken.Type == lexer.TOKEN_END {
			par.RegisterAdvancement(&res)
		} else {
			new_cases, ok := res.Register(par.ElifElseExpression(&par.currToken.Pos)).(*ControlFlow)
			if res.Err != nil || !ok {
				return res
			}
			cntrl.Cases = append(cntrl.Cases, new_cases.Cases...)
			if cntrl.ElseCase == nil {
				cntrl.ElseCase = new_cases.ElseCase
			}
		}

	} else {
		expr := res.Register(par.statement())
		if res.Err != nil {
			return res
		}
		cntrl.Cases = append(cntrl.Cases, &Case{
			Conditon:         condition,
			Stmts:            expr,
			ShouldReturnNull: false,
			BaseNode:         BaseNode{StartPos: &startpos, EndPos: &par.currToken.EndPos},
		})

		new_cases, ok := res.Register(par.ElifElseExpression(&startpos)).(*ControlFlow)
		if res.Err != nil || !ok {
			return res
		}
		cntrl.Cases = append(cntrl.Cases, new_cases.Cases...)
	}
	cntrl.EndPos = &par.currToken.EndPos
	return *res.Succses(&cntrl)
}

// IfExpression builds an IfNode from the collected branches.
func (par *Parser) IfExpression(startPos *position.Position) ParserResult {
	res := ParserResult{}

	cntrlFlw, ok := res.Register(par.IfElifMaker("if")).(*ControlFlow)
	if res.Err != nil || !ok {
		return res
	}
	return *res.Succses(&IfNode{
		Cases:     cntrlFlw.Cases,
		ElseCases: cntrlFlw.ElseCase,
		BaseNode:  BaseNode{StartPos: startPos, EndPos: cntrlFlw.GetEndPos()},
	})
}

// ElseExpression parses an optional "else" branch.
func (par *Parser) ElseExpression(startPos *position.Position) ParserResult {
	res := ParserResult{}
	var cntrl ControlFlow

	if par.currToken.Matches(lexer.TOKEN_KEYWORD, "else") {
		par.RegisterAdvancement(&res)

		if par.currToken.Type != lexer.TOKEN_START {
			return *res.Failure(&LangErr.LangError{
				Name:     "InvalidSyntaxErorr",
				Details:  fmt.Sprintf("Expected '>>' found %s '%s' ", par.currToken.Type, par.currToken.Value),
				StartPos: &par.currToken.Pos,
				EndPos:   &par.currToken.EndPos,
			})
		}
		par.RegisterAdvancement(&res)

		if par.currToken.Type == lexer.TOKEN_NEWLINE {
			par.RegisterAdvancement(&res)
			stmts := res.Register(par.GetStatments())
			if res.Err != nil {
				return res
			}
			cntrl.ElseCase = &Case{ShouldReturnNull: false,
				Stmts:    stmts,
				BaseNode: BaseNode{StartPos: startPos, EndPos: stmts.GetEndPos()},
			}

			if par.currToken.Type == lexer.TOKEN_END {
				par.RegisterAdvancement(&res)
			} else {
				return *res.Failure(&LangErr.LangError{
					Name:     "InvalidSyntaxErorr",
					Details:  fmt.Sprintf("Expected '<<' found %s '%s' ", par.currToken.Type, par.currToken.Value),
					StartPos: &par.currToken.Pos,
					EndPos:   &par.currToken.EndPos,
				})
			}
		} else {
			stmt := res.Register(par.statement())
			if res.Err != nil {
				return res
			}
			cntrl.ElseCase = &Case{
				Stmts:            stmt,
				ShouldReturnNull: false,
				BaseNode:         BaseNode{StartPos: startPos, EndPos: stmt.GetEndPos()},
			}
		}
	}
	return *res.Succses(&cntrl)
}

// ElifElseExpression dispatches to whichever of "elif" or "else" follows.
func (par *Parser) ElifElseExpression(startPos *position.Position) ParserResult {
	res := ParserResult{}
	var cntrl Node

	if par.currToken.Matches(lexer.TOKEN_KEYWORD, "elif") {
		cntrl = res.Register(par.IfElifMaker("elif"))
		if res.Err != nil {
			return res
		}
	} else {
		cntrl = res.Register(par.ElseExpression(&par.currToken.Pos))
		if res.Err != nil {
			return res
		}
	}
	return *res.Succses(cntrl)

}

// FuncExpression: "func" [IDENT] "(" [params] ")" ">>" body
func (par *Parser) FuncExpression() ParserResult {
	res := ParserResult{}
	startPos := par.currToken.Pos
	par.RegisterAdvancement(&res)
	var funcName lexer.Token

	if par.currToken.Type == lexer.TOKEN_IDENTIFIER {
		funcName = par.currToken
		par.RegisterAdvancement(&res)
	}

	if par.currToken.Type != lexer.TOKEN_LPAREN {
		return *res.Failure(&LangErr.LangError{
			Name:     "InvalidSyntaxErorr",
			Details:  fmt.Sprintf("Expected '(' after function declaration found %s '%s' ", par.currToken.Type, par.currToken.Value),
			StartPos: &par.currToken.Pos,
			EndPos:   &par.currToken.EndPos,
		})
	}
	par.RegisterAdvancement(&res)

	// pareses parameters
	var argTokens []lexer.Token
	if par.currToken.Type == lexer.TOKEN_IDENTIFIER {
		argTokens = append(argTokens, par.currToken)
		par.RegisterAdvancement(&res)

		for par.currToken.Type == lexer.TOKEN_COMMA {
			par.RegisterAdvancement(&res)

			if par.currToken.Type != lexer.TOKEN_IDENTIFIER {
				return *res.Failure(&LangErr.LangError{
					Name:     "InvalidSyntaxErorr",
					Details:  fmt.Sprintf("Expected identifier after found %s '%s' ", par.currToken.Type, par.currToken.Value),
					StartPos: &par.currToken.Pos,
					EndPos:   &par.currToken.EndPos,
				})
			}

			argTokens = append(argTokens, par.currToken)
			par.RegisterAdvancement(&res)
		}
		if par.currToken.Type != lexer.TOKEN_RPARENT {
			return *res.Failure(&LangErr.LangError{
				Name:     "InvalidSyntaxErorr",
				Details:  fmt.Sprintf("Expected ')' or ','  after function declaration found %s '%s' ", par.currToken.Type, par.currToken.Value),
				StartPos: &par.currToken.Pos,
				EndPos:   &par.currToken.EndPos,
			})
		}
	} else if par.currToken.Type != lexer.TOKEN_RPARENT {
		if par.currToken.Type != lexer.TOKEN_LPAREN {
			return *res.Failure(&LangErr.LangError{
				Name:     "InvalidSyntaxErorr",
				Details:  fmt.Sprintf("Expected ')' or  identifier after function declaration found %s '%s' ", par.currToken.Type, par.currToken.Value),
				StartPos: &par.currToken.Pos,
				EndPos:   &par.currToken.EndPos,
			})
		}
	}
	par.RegisterAdvancement(&res)

	if par.currToken.Type != lexer.TOKEN_START {
		return *res.Failure(&LangErr.LangError{
			Name:     "InvalidSyntaxErorr",
			Details:  fmt.Sprintf("Expected '>>' after function declaration found %s '%s' ", par.currToken.Type, par.currToken.Value),
			StartPos: &par.currToken.Pos,
			EndPos:   &par.currToken.EndPos,
		})
	}
	par.RegisterAdvancement(&res)
	var body Node

	if par.currToken.Type != lexer.TOKEN_NEWLINE {
		body = res.Register(par.Expression())
		if res.Err != nil {
			return res
		}

		return *res.Succses(&FuncDefNode{
			ArgNameTokens:    argTokens,
			VarNameToken:     funcName,
			BodyNode:         body,
			ShouldReturnNull: true,
			BaseNode:         BaseNode{StartPos: &startPos, EndPos: body.GetEndPos()},
		})
	}
	par.RegisterAdvancement(&res)

	for par.currToken.Type == lexer.TOKEN_NEWLINE {
		par.RegisterAdvancement(&res)
	}

	body = res.Register(par.GetStatments())
	if res.Err != nil {
		return res
	}

	if par.currToken.Type != lexer.TOKEN_END {
		return *res.Failure(&LangErr.LangError{
			Name:     "InvalidSyntaxErorr",
			Details:  fmt.Sprintf("Expected '<<' found %s '%s' ", par.currToken.Type, par.currToken.Value),
			StartPos: &par.currToken.Pos,
			EndPos:   &par.currToken.EndPos,
		})
	}
	par.RegisterAdvancement(&res)
	return *res.Succses(&FuncDefNode{
		ArgNameTokens:    argTokens,
		VarNameToken:     funcName,
		BodyNode:         body,
		ShouldReturnNull: false,
		BaseNode:         BaseNode{StartPos: &startPos, EndPos: &par.currToken.EndPos},
	})

}

//	func (par *Parser) ListCallExpression() ParserResult {
//		res := ParserResult{}
//		par.RegisterAdvancement(&res)
//		return res
//	}
func (par *Parser) ForExpression() ParserResult {
	res := ParserResult{}
	startPos := par.currToken.Pos
	par.RegisterAdvancement(&res)

	if par.currToken.Type != lexer.TOKEN_IDENTIFIER {
		return *res.Failure(&LangErr.LangError{
			Name:     "InvalidSyntaxErorr",
			StartPos: &par.currToken.Pos,
			EndPos:   &par.currToken.EndPos,
			Details:  fmt.Sprintf("Expected Identifier after For loop declartion found %s '%s'", par.currToken.Type, par.currToken.Value),
		})
	}
	pointerTok := par.currToken
	PointerName := StringNode{BaseNode: BaseNode{Token: &pointerTok, StartPos: &pointerTok.Pos, EndPos: &pointerTok.EndPos}}
	par.RegisterAdvancement(&res)

	if par.currToken.Type != lexer.TOKEN_EQ {
		return *res.Failure(&LangErr.LangError{
			Name:     "InvalidSyntaxErorr",
			StartPos: &par.currToken.Pos,
			EndPos:   &par.currToken.EndPos,
			Details:  fmt.Sprintf("Expected '=' after identifier found  %s '%s'", par.currToken.Type, par.currToken.Value),
		})
	}

	par.RegisterAdvancement(&res)
	startingPointer := res.Register(par.Expression())
	if res.Err != nil {
		return res
	}

	if par.currToken.Type != lexer.TOKEN_ARROW {
		return *res.Failure(&LangErr.LangError{
			Name:     "InvalidSyntaxErorr",
			StartPos: &par.currToken.Pos,
			EndPos:   &par.currToken.EndPos,
			Details:  fmt.Sprintf("Expected '->' found %s '%s'", par.currToken.Type, par.currToken.Value),
		})
	}
	par.RegisterAdvancement(&res)

	endPointer := res.Register(par.Expression())
	if res.Err != nil {
		return res
	}
	var skipVal Node

	if par.currToken.Matches(lexer.TOKEN_KEYWORD, "skip") {
		par.RegisterAdvancement(&res)
		skipVal = res.Register(par.Expression())

		if res.Err != nil {
			return res
		}
	}
	if par.currToken.Type != lexer.TOKEN_START {
		return *res.Failure(&LangErr.LangError{
			Name:     "InvalidSyntaxErorr",
			StartPos: &par.currToken.Pos,
			EndPos:   &par.currToken.EndPos,
			Details:  fmt.Sprintf("Expected '>>' found %s '%s' ", par.currToken.Type, par.currToken.Value),
		})
	}
	par.RegisterAdvancement(&res)
	if par.currToken.Type == lexer.TOKEN_NEWLINE {
		par.RegisterAdvancement(&res)

		bodyContent := res.Register(par.GetStatments())
		if res.Err != nil {
			return res
		}
		if par.currToken.Type != lexer.TOKEN_END {
			return *res.Failure(&LangErr.LangError{
				Name:     "InvalidSyntaxErorr",
				StartPos: &par.currToken.Pos,
				EndPos:   &par.currToken.EndPos,
				Details:  fmt.Sprintf("Expected '<<' found %s '%s' ", par.currToken.Type, par.currToken.Value),
			})
		}
		par.RegisterAdvancement(&res)
		return *res.Succses(&ForNode{
			VarNameNode:      &PointerName,
			StartValueNode:   startingPointer,
			EndValueNode:     endPointer,
			SkipValueNode:    skipVal,
			BodyNode:         bodyContent,
			ShouldReturnNull: true,
			BaseNode:         BaseNode{StartPos: &startPos, EndPos: &par.currToken.EndPos},
		})

	}

	bodyContent := res.Register(par.statement())
	if res.Err != nil {
		return res
	}
	return *res.Succses(&ForNode{
		VarNameNode:      &PointerName,
		StartValueNode:   startingPointer,
		EndValueNode:     endPointer,
		SkipValueNode:    skipVal,
		BodyNode:         bodyContent,
		ShouldReturnNull: false,
		BaseNode:         BaseNode{StartPos: &startPos, EndPos: bodyContent.GetEndPos()},
	})
}
func (par *Parser) WhileExpression() ParserResult {
	res := ParserResult{}

	startPos := par.currToken.Pos
	par.RegisterAdvancement(&res)
	conditon := res.Register(par.Expression())
	if res.Err != nil {
		return res
	}

	if par.currToken.Type != lexer.TOKEN_START {
		return *res.Failure(&LangErr.LangError{
			Name:     "InvalidSyntaxErorr",
			Details:  fmt.Sprintf("Expected '>>' found %s '%s' ", par.currToken.Type, par.currToken.Value),
			StartPos: &par.currToken.Pos,
			EndPos:   &par.currToken.EndPos,
		})
	}
	par.RegisterAdvancement(&res)
	if par.currToken.Type == lexer.TOKEN_NEWLINE {
		bodyContent := res.Register(par.GetStatments())
		if res.Err != nil {
			return res
		}
		if par.currToken.Type != lexer.TOKEN_END {
			return *res.Failure(&LangErr.LangError{
				Name:     "InvalidSyntaxErorr",
				Details:  fmt.Sprintf("Expected '<<' found %s '%s' ", par.currToken.Type, par.currToken.Value),
				StartPos: &par.currToken.Pos,
				EndPos:   &par.currToken.EndPos,
			})
		}
		par.RegisterAdvancement(&res)

		return *res.Succses(&WhileNode{
			ConditionNode:    conditon,
			BodyNode:         bodyContent,
			ShouldReturnNull: true,
			BaseNode:         BaseNode{StartPos: &startPos, EndPos: &par.currToken.EndPos},
		})
	}
	bodyContent := res.Register(par.statement())
	if res.Err != nil {
		return res
	}

	return *res.Succses(&WhileNode{
		ConditionNode:    conditon,
		BodyNode:         bodyContent,
		ShouldReturnNull: false,
		BaseNode:         BaseNode{StartPos: &startPos, EndPos: bodyContent.GetEndPos()},
	})
}

func (par *Parser) ListExpression() ParserResult {
	res := ParserResult{}
	var elements []Node
	start := par.currToken.Pos

	par.RegisterAdvancement(&res)
	if par.currToken.Type == lexer.TOKEN_RSQUARE {
		par.RegisterAdvancement(&res)

	} else {
		elements = append(elements, res.Register(par.Expression()))
		if res.Err != nil {
			return *res.Failure(&LangErr.LangError{
				Name:     "InvalidSyntaxErorr",
				Details:  fmt.Sprintf("Expected ']' , keyword, identifier  or values found %s '%s' ", par.currToken.Type, par.currToken.Value),
				StartPos: &start,
				EndPos:   &par.currToken.EndPos,
			})
		}

		for par.currToken.Type == lexer.TOKEN_COMMA {
			par.RegisterAdvancement(&res)
			elements = append(elements, res.Register(par.Expression()))
			if res.Err != nil {
				return res
			}
		}

		if par.currToken.Type != lexer.TOKEN_RSQUARE {
			return *res.Failure(&LangErr.LangError{
				Name:     "InvalidSyntaxErorr",
				Details:  fmt.Sprintf("Expected ',' or ']' found %s '%s' ", par.currToken.Type, par.currToken.Value),
				StartPos: &start,
				EndPos:   &par.currToken.EndPos,
			})
		}
		par.RegisterAdvancement(&res)
	}

	return *res.Succses(&ListNode{
		Elements: elements,
		BaseNode: BaseNode{
			StartPos: &start,
			EndPos:   &par.currToken.EndPos,
		},
	})
}
