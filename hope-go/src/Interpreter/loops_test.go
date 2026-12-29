package interpreter

import (
	"fmt"
	"testing"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
)

var loopCases = []testCase{
	{`for i= 1 -> 5 >> i`, []string{"list:[INTEGER:1 INTEGER:2 INTEGER:3 INTEGER:4]"}, nil},
	{`for i= 1 -> 5 >> let a = i `, []string{"list:[INTEGER:1 INTEGER:2 INTEGER:3 INTEGER:4]"}, nil},
	{`for i= 1 -- 5 >> i `, nil, &LangErr.LangError{Name: "InvalidSyntaxErorr", Details: "Expected '->' found UNTIL ''"}},
	{`let i= 0 ;while i < 5 >> i +=1 ;i == 4`, []string{"INTEGER:0", "list:[INTEGER:1 INTEGER:2 INTEGER:3 INTEGER:4 INTEGER:5]", "BOOL:false"}, nil},
	{`let i = 0
	            while i < 5 >> i +=  1
	            i
	            `, []string{"INTEGER:0", "list:[INTEGER:1 INTEGER:2 INTEGER:3 INTEGER:4 INTEGER:5]", "INTEGER:5"}, nil},
	{`let i = 0
	            while i < 10 >>
	                i +=  1
	                if i == 5  >> break
	            <<
	            i
	            `, []string{"INTEGER:0", "<nil>", "INTEGER:5"}, nil},
	{`
	for i = 1 -> 5 >> 
    	for i = 1 -> 6 >> print(i)
	<< 
	            `, []string{"<nil>"}, nil},

	{`let counter = 0
	            for i = 0 -> 10 >>
	                if i == 5 | i == 7 >> continue
	                counter += 1
	            <<
	            counter
	            `, []string{"INTEGER:0", "<nil>", "INTEGER:8"}, nil},
	{`let counter = 0
	            for i = 0 -> 10 skip 2 >>
	                counter += 1
	            <<
	            counter
	            `, []string{"INTEGER:0", "<nil>", "INTEGER:5"}, nil},
	{`let i=0
	            while i < 5 >>
	                i = 1 + i
	            <<
	            i == 4
	            `, []string{"INTEGER:0", "<nil>", "BOOL:false"}, nil},

	{`let counter = 0
	            for i = 0 -> 10 skip "a" >>
	                counter += 1
	            <<
	            counter
	            `, []string{}, &LangErr.LangError{Name: "RuntimeError", Details: "Can only use interger as for-loop skip value"}},
	{`let counter = 0
	            for i = 'a' -> 10 skip 2 >>
	                counter += 1
	            <<
	            counter
	            `, []string{}, &LangErr.LangError{Name: "RuntimeError", Details: "Can only use interger as for-loop starting index"}},
	{`let i=0
	            while a + 1 >>
	                i = 1 + i
	            <<
	            i == 4
	            `, []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "Expected Bool conditon Found "}},
}

func TestLoops(t *testing.T) {
	for i, Case := range loopCases {
		name := fmt.Sprintf("case_%02d", i)
		t.Run(name, func(t *testing.T) {

			runner(Case, t)
		})
	}
}
