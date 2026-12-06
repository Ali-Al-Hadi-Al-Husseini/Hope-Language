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
		t.Error("Lexer produced err")
		return
	}
	par := parser.CreateParser(tokens)
	ast := par.Parse()
	if ast.Err != nil {
		t.Error("Parser produced err")
		return
	}
	inter := createInterPreter()
	context := Context{Display: "<module>", Table: &SymbolTable{Symbols: inter.GlobalSymbolTable.Symbols}}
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
		t.Errorf("Interprter(%q) = %v; want %v\n", Case.code, res, Case.expected)
	}

}
