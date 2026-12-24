package interpreter

import (
	"fmt"
	"testing"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
)

var funcCases = []testCase{

	{` func add(a,b) >>  a + b
                let z = add(1,2)   
                `, []string{"func:add(a,b)", "INTEGER:3"}, nil},
	{`let add =  func (a,b) >>  a + b
                let z = add(1,2)   
                `, []string{"func:(a,b)", "INTEGER:3"}, nil},
	{`let add =  func (a,b) >> 
                return a + b
                <<
                let z = add(1,2)   
                `, []string{"func:(a,b)", "INTEGER:3"}, nil},
	{`func add (a,b) >> 

                    if a > b >>
                        return a+b + 1 
                    else >> 
                        return a + b -1
                    <<
                <<
                let z = add(1,2)   
                `, []string{"func:add(a,b)", "INTEGER:2"}, nil},

	{`func add (a) >> 
                if a == 0 >> return 0
                return 1 + add(a -1)
                <<
                let z = add(7) 
                `, []string{"func:add(a)", "INTEGER:7"}, nil},

	{`
    print("hola");
    println("amgio");
                `, []string{"<nil>", "<nil>"}, nil},
	{`func add (a) >> 
        if a == 0 >> return  
        return a
        <<
        let z = add(0)  + 1
                `, []string{"func:add(a)", "FLOAT:1"}, nil},

	{`func add (a) >> 
        if a == 0 >> return 0
        return 1 + add(a -1)
        <<
        let add = "hola"
        let z = add(7) 
                `, []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "Non Function objects are not Callable"}},

	{`func add (a) >> 
        if a == 0 >> return 0
        return 1 + add(a -1)
        <<
        let add = "hola"
        let z = add(7) 
                `, []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "Non Function objects are not Callable"}},
}

func TestFunc(t *testing.T) {
	for i, Case := range funcCases {
		name := fmt.Sprintf("case_%02d", i)
		t.Run(name, func(t *testing.T) {
			runner(Case, t)
		})
	}
}
