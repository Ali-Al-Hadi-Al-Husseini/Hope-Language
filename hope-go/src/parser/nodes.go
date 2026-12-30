package parser

import (
	"fmt"

	position "github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/Position"
	lexer "github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/lexer"
)

// Node is implemented by every element of the syntax tree.
type Node interface {
	String() string
	GetEndPos() *position.Position
	GetStartPos() *position.Position
}

// BaseNode holds the fields shared by all nodes. Embed it to get
// the position getters and a default String method.
type BaseNode struct {
	Name     string
	Token    *lexer.Token
	StartPos *position.Position
	EndPos   *position.Position
}

func (node *BaseNode) GetEndPos() *position.Position {
	return node.EndPos
}
func (node *BaseNode) GetStartPos() *position.Position {
	return node.StartPos
}
func (node *BaseNode) String() string {
	return fmt.Sprintf("%v__%v", node.Token.String(), node.Name)
}

type StringNode struct {
	BaseNode
}

type NumberNode struct {
	BaseNode
}

type ListNode struct {
	Elements []Node
	BaseNode
}

func (node *ListNode) String() string {
	bodyNodes := make([]string, len(node.Elements))
	for idx, elemn := range node.Elements {
		bodyNodes[idx] = elemn.String()
		if len(node.Elements) > 1 && idx != len(node.Elements)-1 {
			bodyNodes[idx] += ","
		}
	}
	return fmt.Sprintf("ListNode__%v", bodyNodes)
}

// ListAcssesNode reads one element of a list by index.
type ListAcssesNode struct {
	Ident string // name of the list variable
	Index string // index as written in the source
	BaseNode
}

func (node *ListAcssesNode) String() string {
	return fmt.Sprintf("__%v__%v__ListacssesNode", node.Ident, node.Index)
}

// UnaryOperationNode applies an operator to a single operand.
type UnaryOperationNode struct {
	Rep     int // presumably how many times the operator repeats
	OpToken lexer.Token
	Node    Node // the operand
	BaseNode
}

func (node *UnaryOperationNode) String() string {
	return fmt.Sprintf("(%s, %v)", node.OpToken.String(), node.Node)
}

// BinOpertaionNode applies an operator to two operands.
type BinOpertaionNode struct {
	LeftNode  Node
	Operation lexer.Token
	RightNode Node
	BaseNode
}

func (node *BinOpertaionNode) String() string {
	// left and right are flipped because an erro in python code where leftnode and right node are flipped in __init__
	return fmt.Sprintf("( %v %v %v )", node.RightNode, node.Operation.String(), node.LeftNode)
}

// VarAssignNode assigns a value to a variable.
type VarAssignNode struct {
	NameToken lexer.Token
	ValueNode Node
	OpToken   *lexer.Token // assignment operator, may be nil
	BaseNode
}

func (node *VarAssignNode) String() string {
	return fmt.Sprintf("%v__var_assign_node", node.NameToken.String())
}

// VarAccessNode reads a variable's value.
type VarAccessNode struct {
	BaseNode
}

func (node *VarAccessNode) String() string {
	return fmt.Sprintf("%v__var_access_node", node.Token)
}

// IfNode is an if statement with its branches.
type IfNode struct {
	Cases     []Node
	ElseCases Node
	BaseNode
}

func (node *IfNode) String() string {
	casesNode := make([]string, len(node.Cases))
	for idx, elemn := range node.Cases {
		casesNode[idx] = elemn.String()
	}
	return fmt.Sprintf("%v__%v__IfNode", casesNode, node.ElseCases)
}

// ForNode is a counted loop.
type ForNode struct {
	StartValueNode   Node
	EndValueNode     Node
	VarNameNode      Node // loop variable
	SkipValueNode    Node // step size
	BodyNode         Node
	ShouldReturnNull bool // if true the loops yields no value
	BaseNode
}

func (node *ForNode) String() string {
	return fmt.Sprintf("For_Node__%v", node.BodyNode)
}

// ControlFlow groups conditional cases with an optional else
type ControlFlow struct {
	Cases    []Node
	ElseCase Node
	BaseNode
}

// Case is a single branch. Conditon is nil when there is no test.
type Case struct {
	Conditon         Node
	Stmts            Node
	ShouldReturnNull bool
	BaseNode
}

func (node *Case) String() string {
	if node.Conditon != nil {
		return fmt.Sprintf("(%v, %v, %v)", node.Conditon, node.Stmts, node.ShouldReturnNull)
	}
	return fmt.Sprintf("(%v, %v)", node.Stmts, node.ShouldReturnNull)
}

// WhileNode repeats BodyNode while ConditionNode is true.

type WhileNode struct {
	ConditionNode    Node
	BodyNode         Node
	ShouldReturnNull bool
	BaseNode
}

func (node *WhileNode) String() string {
	return fmt.Sprintf("While_Node__%v", node.BodyNode)
}

type FuncDefNode struct {
	ArgNameTokens    []lexer.Token //parameter names
	BodyNode         Node
	VarNameToken     lexer.Token // function name
	ShouldReturnNull bool

	BaseNode
}

func (node *FuncDefNode) String() string {
	return fmt.Sprintf("functionDefNode__%v__%v", node.VarNameToken.String(), node.BodyNode.String())
}

// CallNode calls a function with arguments.
type CallNode struct {
	NodeToCall Node
	ArgNodes   []Node
	BaseNode
}

func (node *CallNode) String() string {
	return fmt.Sprintf("%v__Call_Node", node.NodeToCall)
}

// returns from a function
type ReturnNode struct {
	Node Node
	BaseNode
}

func (node *ReturnNode) String() string {
	return "__ReturnNode__"
}

// exits  the envclosing llop
type BreakNode struct {
	BaseNode
}

func (node *BreakNode) String() string {
	return "__BreakNode__"
}

// skip to the nest loop iteration
type ContinueNode struct {
	BaseNode
}

func (node *ContinueNode) String() string {
	return "__ContinueNode__"
}
