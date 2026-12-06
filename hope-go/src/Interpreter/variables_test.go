package interpreter

import (
	"fmt"
	"testing"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
)

var varCases = []testCase{
	{"let x = 0;", []string{"int:0"}, nil},
	{"let x = 'test_case'; ", []string{"string:test_case"}, nil},
	{"let x = 17; ", []string{"int:17"}, nil},
	{"let a = 18; a += 1 ; ", []string{"int:18", "int:19"}, nil},
	{"let a = 18; a *= 1 ; ", []string{"int:18", "int:18"}, nil},
	{"let a = 18; a *= 2 ;", []string{"int:18", "int:36"}, nil},
	{"let a = 18; a /= 2 ; ", []string{"int:18", "float:9"}, nil},
	{"let a = 18; a -= 2 ; ", []string{"int:18", "int:16"}, nil},
	{"let a = 'hello'; a *= 2 ;", []string{"string:hello", "string:hellohello"}, nil},
	{"let x = abc; ", []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "abc is not defined"}},
	{"abc = x ;", []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "x is not defined"}},
	{"x = abc;", []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "abc is not defined"}},
	{"let x = 1;  z + x", []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "z is not defined"}},
}

func TestVar(t *testing.T) {
	for i, Case := range varCases {
		name := fmt.Sprintf("case_%02d", i)
		t.Run(name, func(t *testing.T) {
			runner(Case, t)
		})
	}
}
