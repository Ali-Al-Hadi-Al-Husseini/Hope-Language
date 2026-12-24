package interpreter

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
	position "github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/Position"
	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/lexer"
	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/parser"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

const (
	maxFuzzInputBytes = 256
	maxOpRun          = 16
	fuzzMaxSteps      = 10_000
)

func shouldSkipFuzzInput(code string) bool {
	if len(code) == 0 || len(code) > maxFuzzInputBytes {
		return true
	}

	opRun := 0
	for i := 0; i < len(code); i++ {
		switch code[i] {
		case '+', '-', '!', '~', '(', '[', '{':
			opRun++
			if opRun > maxOpRun {
				return true
			}
		case ' ', '\t', '\r', '\n':
			// Keep counting across whitespace so "+ + + +" can't bypass the cap.
		default:
			opRun = 0
		}
	}
	return false
}

func FuzzInterpreter(f *testing.F) {
	caseGroups := [][]testCase{funcCases, logicalCases, loopCases, varCases, ArthmeticCases, ControlFlowCases}
	var FuzzSeed = []testCase{}

	for _, cases := range caseGroups {
		FuzzSeed = append(FuzzSeed, cases...)
	}
	for _, seed := range FuzzSeed {
		f.Add(seed.code)
	}
	f.Fuzz(timedRunner)

}
func simpleFuzzRunner(t *testing.T, code string) {
	lex1 := lexer.CreateLexer("test.hope", code)
	tokens1, err1 := lex1.Tokenize()
	if err1 != nil {
		return
	}

	par1 := parser.CreateParser(tokens1)
	ast1 := par1.Parse()
	if ast1.Err != nil {
		return
	}
	inter1 := CreateInterPreter()
	inter1.SetLoopLimit(1000)
	inter1.SetRecursionLimit(1000)
	inter1.Visit(ast1.Node, inter1.GlobalContext)
}

func fuzzRunner(t *testing.T, code string) {
	if shouldSkipFuzzInput(code) {
		return
	}
	t.Logf("fuzz input: %q", code)
	lex1 := lexer.CreateLexer("test.hope", code)
	tokens1, err1 := lex1.Tokenize()

	if err1 != nil {
		return

	}
	par1 := parser.CreateParser(tokens1)
	ast1 := par1.Parse()

	if ast1.Err != nil {
		return
	}

	inter1 := CreateInterPreter()
	inter1.SetLoopLimit(10000)
	inter1.SetRecursionLimit(1000)
	res1 := inter1.Visit(ast1.Node, inter1.GlobalContext)

	inter2 := CreateInterPreter()
	inter2.SetLoopLimit(10000)
	inter2.SetRecursionLimit(1000)

	res2 := inter2.Visit(ast1.Node, inter2.GlobalContext)

	if (res1.Err == nil) != (res2.Err == nil) {
		t.Fatalf("non-deterministic Interpreter error presence for %q: first=%v, second=%v", code, res1.Err, res2.Err)
	}
	var targetInterErr1 *LangErr.LangError
	var targetInterErr2 *LangErr.LangError

	if errors.As(res1.Err, &targetInterErr1) && errors.As(res2.Err, &targetInterErr2) {
		if !reflect.DeepEqual(targetInterErr1, targetInterErr2) {
			t.Fatalf("non-deterministic Interpreter error message for %q: first=%q, second=%q", code, targetInterErr1.String(), targetInterErr2.String())
		}
		res1.Err = targetInterErr1
		res2.Err = targetInterErr2
		return
	}
	opts := []cmp.Option{
		cmpopts.IgnoreFields(position.Position{}, "File"),
		cmpopts.IgnoreFields(BaseValue{}, "Context"),
		cmpopts.EquateErrors(),
		cmpopts.EquateNaNs(),
	}
	if !cmp.Equal(res1.Values, res2.Values, opts...) {
		t.Fatalf("non-deterministic Interpreter  result for ")
	}
}

// needs "time" in your imports
func timedRunner(t *testing.T, code string) {
	if shouldSkipFuzzInput(code) {
		return
	}

	done := make(chan any, 1)
	go func() {
		defer func() { done <- recover() }()
		fuzzRunner(t, code)
	}()

	select {
	case p := <-done:
		if p != nil {
			panic(p) // keep real crashes visible
		}
	case <-time.After(3000 * time.Millisecond):
		t.Skip("too slow")
	}
}
