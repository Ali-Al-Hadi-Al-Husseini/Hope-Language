package interpreter

import (
	"fmt"
	"testing"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
)

var varCases = []testCase{
	{"let x = 0; print(x+1)", []string{"int:0", "int:1"}, nil},
	{"let x = 'test_case'; print(x + 'hello')", []string{"test_case", "test_case hello"}, nil},
	{"let x = 17; print(x*2 + 7 / 3 - 8)", []string{"int:17", "float:28.333333333333336"}, nil},
	{"let a = 18; a += 1 ; print(a)", []string{"int:18", "int:19", "int:19"}, nil},
	{"let a = 18; a *= 1 ; print(a)", []string{"int:18", "int:18", "int:18"}, nil},
	{"let a = 18; a *= 2 ; print(a)", []string{"int:18", "int:36", "int:36"}, nil},
	{"let a = 18; a /= 2 ; print(a)", []string{"int:18", "float:9.0", "float:9.0"}, nil},
	{"let a = 18; a -= 2 ; print(a)", []string{"int:18", "int:16", "int:16"}, nil},
	{"let a = 'hello'; a *= 2 ; print(a)", []string{"hello", "hellohello", "hellohello"}, nil},
	{"let x = abc; print(x+1)", []string{}, &LangErr.LangError{Name: "RunTimeError"}},
	{"abc = x ;", []string{}, &LangErr.LangError{Name: "InvalidSyntaxErorr"}},
	{"x = abc; print(x+1)", []string{}, &LangErr.LangError{Name: "RunTimeError"}},
	{"let x = 1; print(abc+1)", []string{}, &LangErr.LangError{Name: "RunTimeError"}},
}

func TestVar(t *testing.T) {
	for i, Case := range varCases {
		name := fmt.Sprintf("case_%02d", i)
		t.Run(name, func(t *testing.T) {
			runner(Case, t)
		})
	}
}
