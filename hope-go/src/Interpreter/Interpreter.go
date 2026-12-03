package interpreter

import "github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/parser"

type Interpreter struct {
}

func (inter *Interpreter) Visit(node parser.Node, context Context) {

	switch node.(type) {
	case *parser.ListNode:

	}

}
