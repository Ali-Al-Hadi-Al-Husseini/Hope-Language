package interpreter

import (
	"errors"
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

func runner(Case testCase, t *testing.T) {
	lexer := lexer.CreateLexer("test.hope", Case.code)
	tokens, err := lexer.Tokenize()
	if err != nil {
		errCheck(err, Case, t, "Lexer")
		return
	}
	par := parser.CreateParser(tokens)
	ast := par.Parse()
	if ast.Err != nil {
		errCheck(ast.Err, Case, t, "Parser")
		return
	}
	inter := CreateInterPreter()
	context := Context{Display: "<module>", Table: &SymbolTable{Symbols: inter.GlobalSymbolTable.Symbols}}
	interRes := inter.Visit(ast.Node, context)

	errCheck(interRes.Err, Case, t, "Interprter")
	res := interRes.ResString()

	if !reflect.DeepEqual(res, Case.expected) {
		t.Errorf("Interprter(%q) = %v; want %v\n", Case.code, res, Case.expected)
	}

}

func errCheck(Err error, Case testCase, t *testing.T, engine string) {
	if Err != nil {
		var targetErr *LangErr.LangError
		if errors.As(Err, &targetErr) {
			if targetErr.Name != Case.error.Name || targetErr.Details != Case.error.Details {
				t.Errorf("%s(%q) = %v; want %v\n", engine, Case.code, targetErr.Name, Case.error.Name)
				t.Errorf("%s(%q) = %v; want %v\n", engine, Case.code, targetErr.Details, Case.error.Details)
			}
		}
		return
	}
}
