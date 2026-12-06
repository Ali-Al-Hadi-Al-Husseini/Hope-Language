package interpreter

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/lexer"
	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/parser"
)

type testCase struct {
	code     string
	expected []string
	error    *LangErr.LangError
}

var ArthmeticCases = []testCase{
	{"let x = 0;", []string{"int:0"}, nil},

	{"(2+1)", []string{"int:3"}, nil},
	{"(-2+1)", []string{"int:-1"}, nil},
	{"(7 * 2)", []string{"int:14"}, nil},
	{"(7 * 3)", []string{"int:21"}, nil},
	{"(3 / 3)", []string{"float:1.0"}, nil},
	{"(9 / 3 )", []string{"float:3.0"}, nil},
	{"(9 / 3  + 1)", []string{"float:4.0"}, nil},
	{"(6 / 3  + 2 )", []string{"float:4.0"}, nil},
	{"(9 / 3  * 2 )", []string{"float:6.0"}, nil},
	{"(9 / 3  - 1)", []string{"float:2.0"}, nil},
	{"(6 / 3  - 2 )", []string{"float:0.0"}, nil},
	{"(9 / 3  * -2 )", []string{"float:-6.0"}, nil},
	{"((9 / 3)  * 0 )", []string{"float:0.0"}, nil},
	{"(3 / 3) * (1 + 3)", []string{"float:4.0"}, nil},
	{"(9 / 3) * (2 * 5) ", []string{"float:30.0"}, nil},
	{"(1 + 3) - (1 - 7)", []string{"float:10"}, nil},
	{"(2 * 6.5) / (2 + 11)", []string{"float:1.0"}, nil},
	{"(2 * 6.5) / (2 + 11) + (1 + 3) - (1 - 7) - 1", []string{"float:10.0"}, nil},
	{"(9 / 3 ) * (1+1.7)", []string{"float:8.1"}, nil},
	{"((9 / 3) / 0 )", []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "Divison By Zero"}},
	{" 'abc' * 'xyz ", []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "Illegal operation"}},
}

func TestArthemtics(t *testing.T) {
	for i, Case := range ArthmeticCases {
		name := fmt.Sprintf("case_%02d", i)
		t.Run(name, func(t *testing.T) {
			runner(Case, t)
		})
	}
}
func runner(Case testCase, t *testing.T) {
	lexer := lexer.CreateLexer("test.hope", Case.code)
	tokens, err := lexer.Tokenize()
	if err != nil {
		t.Error("Lexer produced err")
		return
	}
	par := parser.CreateParser(tokens)
	ast := par.Parse()
	if ast.Err != nil {
		t.Error("Parser produced err")
		return
	}
	inter := Interpreter{}
	context := Context{Display: "<module>", Table: &SymbolTable{Symbols: make(map[string]Val)}}
	interRes := inter.Visit(ast.Node, context)

	if interRes.Err != nil {
		var targetErr *LangErr.LangError
		if errors.As(interRes.Err, &targetErr) {
			if !reflect.DeepEqual(targetErr, Case.error) {
				t.Errorf("Interprter(%q) = %v; want %v\n", Case.code, targetErr.Details, Case.error.Details)
			}
		}
		return
	}
	res := interRes.ResString()

	if !reflect.DeepEqual(res, Case.expected) {
		t.Error("test case Failed")
	}

}
