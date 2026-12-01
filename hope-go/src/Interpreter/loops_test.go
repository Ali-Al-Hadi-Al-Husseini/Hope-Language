package interpreter

import (
	"fmt"
	"testing"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
)

var loopCases = []testCase{
	{`for i= 1 -> 5 >> print(i)`, []string{"list:['string:1','string:2','string:3','string:4']"}, nil},
	{`for i= 1 -> 5 >> let a = i `, []string{"list:['int:1','int:2','int:3','int:4']"}, nil},
	{`for i= 1 -- 5 >> print(i) `, nil, &LangErr.LangError{Name: "InvalidSyntaxErorr", Details: "Expected '->' found UNTIL ''"}},
	{`let i = 0
                while i < 5 >> i +=  1
                print(i)
                `, []string{"int:0", "list:['int:1','int:2','int:3','int:4','int:5']", "5"}, nil},
	{`let i = 0
                while i < 10 >> 
                    i +=  1
                    if i == 5  >> break
                <<
                print(i)
                `, []string{"int:0", "int:0", "string:5"}, nil},
	{`let counter = 0
                for i = 0 -> 10 >>
                    if i == 5 | i == 7 >> continue
                    counter += 1
                <<
                print(counter)
                `, []string{"int:0", "int:0", "string:8"}, nil},
	{`let i=0
                while i < 5 >>
                    print(i) 
                    i = 1 + i 
                <<
                print(i == 4)
                `, []string{"int:0", "int:0", "string:0"}, nil},
}

func TestLoops(t *testing.T) {
	for i, Case := range loopCases {
		name := fmt.Sprintf("case_%02d", i)
		t.Run(name, func(t *testing.T) {
			runner(Case, t)
		})
	}
}
