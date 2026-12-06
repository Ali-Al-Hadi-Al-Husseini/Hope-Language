package interpreter

import (
	"fmt"
	"testing"
)

var funcCases = []testCase{

	{` func add(a,b) >>  a + b
                let z = add(1,2)   
                `, []string{"func:add(a,b)", "INTEGER:3"}, nil},
	{`let add =  func (a,b) >>  a + b
                let z = add(1,2)   
                `, []string{"func:add(a,b)", "INTEGER:3"}, nil},
	{`let add =  func (a,b) >> 
                return a + b
                <<
                let z = add(1,2)   
                `, []string{"func:add(a,b)", "INTEGER:3"}, nil},
	{`func add (a,b) >> 

                    if a > b >>
                        return a+b + 1 
                    else >> 
                        return a + b -1
                    <<
                <<
                let z = add(1,2)   
                `, []string{"func:add(a,b)", "INTEGER:2"}, nil},
}

func TestFunc(t *testing.T) {
	for i, Case := range funcCases {
		name := fmt.Sprintf("case_%02d", i)
		t.Run(name, func(t *testing.T) {
			runner(Case, t)
		})
	}
}
