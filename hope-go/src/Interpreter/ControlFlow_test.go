package interpreter

import (
	"fmt"
	"testing"
)

var ControlFlowCases = []testCase{
	{`if true >> let x = "i"`, []string{"string:i"}, nil},
	{`if false >> "Hola Amigo!"`, []string{"string:Hola Amigo!"}, nil},
	{`if true >> 6 * 7`, []string{"string:36"}, nil},
	{` let a = 2 
                if a < 2 >> 
                    a  + 1
                elif a == 2 >> 
                    a-1
                else >>
                    a * 7 
                <<
                `, []string{"INTEGER:3", "INTEGER:1", "INTEGER:15"}, nil},
}

func TestControlFlow(t *testing.T) {
	for i, Case := range ControlFlowCases {
		name := fmt.Sprintf("case_%02d", i)
		t.Run(name, func(t *testing.T) {
			runner(Case, t)
		})
	}
}
