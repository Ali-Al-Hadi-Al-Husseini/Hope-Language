package interpreter

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/lexer"
	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/parser"
)

// const (
// 	maxFuzzInputBytes = 256
// 	// maxOpRun          = 16
// 	// fuzzMaxSteps      = 10_000
// )

// func shouldSkipFuzzInput(code string) bool {
// 	if len(code) == 0 || len(code) > maxFuzzInputBytes {
// 		return true
// 	}

// 	opRun := 0
// 	for i := 0; i < len(code); i++ {
// 		switch code[i] {
// 		case '+', '-', '!', '~', '(', '[', '{':
// 			opRun++
// 			if opRun > maxOpRun {
// 				return true
// 			}
// 		case ' ', '\t', '\r', '\n':
// 			// Keep counting across whitespace so "+ + + +" can't bypass the cap.
// 		default:
// 			opRun = 0
// 		}
// 	}
// 	return false
// }

func FuzzInterpreter(f *testing.F) {
	caseGroups := [][]testCase{funcCases, logicalCases, loopCases, varCases, ArthmeticCases, ControlFlowCases}
	var FuzzSeed = []testCase{}

	for _, cases := range caseGroups {
		FuzzSeed = append(FuzzSeed, cases...)
	}
	for _, seed := range FuzzSeed {
		f.Add(seed.code)
	}
	f.Fuzz(fuzzRunner)

}

// func simpleFuzzRunner(t *testing.T, code string) {
// 	lex1 := lexer.CreateLexer("test.hope", code)
// 	tokens1, err1 := lex1.Tokenize()
// 	if err1 != nil {
// 		return
// 	}

// 	par1 := parser.CreateParser(tokens1)
// 	ast1 := par1.Parse()
// 	if ast1.Err != nil {
// 		return
// 	}
// 	inter1 := CreateInterPreter()
// 	inter1.SetLoopLimit(1000)
// 	inter1.SetRecursionLimit(1000)
// 	inter1.Visit(ast1.Node, inter1.GlobalContext)
// }

func fuzzRunner(t *testing.T, code string) {
	// t.Parallel()
	// if shouldSkipFuzzInput(code) {
	// 	return
	// }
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
	inter1.SetLoopLimit(1000)
	inter1.SetRecursionLimit(1000)
	res1 := inter1.Visit(ast1.Node, inter1.GlobalContext)

	inter2 := CreateInterPreter()
	inter2.SetLoopLimit(1000)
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
	if res1.Err != nil && res2.Err != nil {
		if !resComparer(&res1, &res2) {
			t.Fatalf("non-deterministic Interpreter  result for %v %v != %v", code, res1.ResString(), res2.ResString())
		}
	}

}

func resComparer(res1, res2 *RuntimeResult) bool {
	if len(res1.Values) != len(res2.Values) {
		return false
	}
	if !compareVals(res1.Value, res2.Value) {
		return false
	}
	for i, res_1 := range res1.Values {
		res_2 := res2.Values[i]
		if !resComparer(&res_1, &res_2) {
			return false
		}

	}

	return true
}

func compareVals(val1, val2 Val) bool {
	switch value1 := val1.(type) {
	case *hpNumber:
		value2, ok := val2.(*hpNumber)
		if !ok {
			return false
		}

		return value1.Value == value2.Value
	case *hpString:
		value2, ok := val2.(*hpString)
		if !ok {
			return false
		}
		return value1.Value == value2.Value

	case *hpFunction:
		value2, ok := val2.(*hpFunction)
		if !ok {
			return false
		}

		return value1.Name == value2.Name

	case *builtInFunc:
		value2, ok := val2.(*builtInFunc)
		if !ok {
			return false
		}
		argsAreEqual := slices.Compare(value1.ArgNames, value2.ArgNames)
		return value1.Name == value2.Name && argsAreEqual == 0

	case *hpList:
		value2, ok := val2.(*hpList)
		if !ok {
			return false
		}
		if len(value1.Elements) != len(value2.Elements) {
			return false
		}
		for i, val_1 := range value1.Elements {
			val_2 := value2.Elements[i]
			if !compareVals(val_1, val_2) {
				return false
			}
		}

	}

	return true
}

// var fuzzSem = make(chan struct{}, 4)

// func timedRunner(t *testing.T, code string) {
// 	if shouldSkipFuzzInput(code) {
// 		return
// 	}
// 	fuzzSem <- struct{}{}

// 	done := make(chan any, 1)
// 	go func() {
// 		defer func() { <-fuzzSem }()
// 		defer func() { done <- recover() }()
// 		fuzzRunner(t, code)
// 	}()

// 	timer := time.NewTimer(2000 * time.Millisecond)
// 	defer timer.Stop()

// 	select {
// 	case p := <-done:
// 		if p != nil {
// 			panic(p) // keep real crashes visible
// 		}
// 	case <-timer.C:
// 		t.Skip("too slow")
// 	}
// }
