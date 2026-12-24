package interpreter

import (
	"fmt"
	"testing"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
)

var varCases = []testCase{
	{"let x = 0;", []string{"INTEGER:0"}, nil},
	{"let x = 'test_case'; ", []string{"string:test_case"}, nil},
	{"let x = 17; ", []string{"INTEGER:17"}, nil},
	{"let a = 18; a += 1 ; ", []string{"INTEGER:18", "INTEGER:19"}, nil},
	{"let a = 18; a *= 1 ; ", []string{"INTEGER:18", "INTEGER:18"}, nil},
	{"let a = 18; a *= 2 ;", []string{"INTEGER:18", "INTEGER:36"}, nil},
	{"let a = 18; a /= 2 ; ", []string{"INTEGER:18", "FLOAT:9"}, nil},
	{"let a = 18; a -= 2 ; ", []string{"INTEGER:18", "INTEGER:16"}, nil},
	{"let a = 'hello'; a *= 2 ;", []string{"string:hello", "string:hellohello"}, nil},
	{"let x = abc; ", []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "abc is not defined"}},
	{"abc = x ;", []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "x is not defined"}},
	{"x = abc;", []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "abc is not defined"}},
	{"let x = 1;  z + x", []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "z is not defined"}},
	{"let x = 1; x = 1 + 'z' ", []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "Illegal Operation"}},

	// list tests
	{"let x = [1,2,3,4];x[0]", []string{"list:[INTEGER:1 INTEGER:2 INTEGER:3 INTEGER:4]", "INTEGER:1"}, nil},
	{"let y = ['2',3,'1'];y[0]", []string{"list:[string:2 INTEGER:3 string:1]", "string:2"}, nil},
	{"let abc = [1+1,2+2,3 +3,4 +4]; abc[0];abc[1]", []string{"list:[INTEGER:2 INTEGER:4 INTEGER:6 INTEGER:8]", "INTEGER:2", "INTEGER:4"}, nil},
	{"let x = 1; x[0]", []string{}, &LangErr.LangError{Name: "RuntimeError", Details: "x object is not subscriptable"}},
	{"x[0]", []string{}, &LangErr.LangError{Name: "RuntimeError", Details: "x not decalred yet"}},
}

func TestVar(t *testing.T) {
	for i, Case := range varCases {
		name := fmt.Sprintf("case_%02d", i)
		t.Run(name, func(t *testing.T) {
			runner(Case, t)
		})
	}
}
