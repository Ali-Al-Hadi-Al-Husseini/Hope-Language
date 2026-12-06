package interpreter

import (
	"fmt"
	"testing"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
)

var ArthmeticCases = []testCase{
	{"(2+1)", []string{"INTEGER:3"}, nil},
	{"(7 * 2)", []string{"INTEGER:14"}, nil},
	{"(7 * 3)", []string{"INTEGER:21"}, nil},
	{"(3 / 3)", []string{"FLOAT:1"}, nil},
	{"(9 / 3 )", []string{"FLOAT:3"}, nil},
	{"(9 / 3  + 1)", []string{"FLOAT:4"}, nil},
	{"(6 / 3  + 2 )", []string{"FLOAT:4"}, nil},
	{"(9 / 3  * 2 )", []string{"FLOAT:6"}, nil},
	{"(9 / 3  - 1)", []string{"FLOAT:2"}, nil},
	{"(6 / 3  - 2 )", []string{"FLOAT:0"}, nil},
	{"((9 / 3)  * 0 )", []string{"FLOAT:0"}, nil},
	{"(3 / 3) * (1 + 3)", []string{"FLOAT:4"}, nil},
	{"(9 / 3) * (2 * 5) ", []string{"FLOAT:30"}, nil},
	{"(1 + 3) - (1 - 7)", []string{"INTEGER:10"}, nil},
	{"(2 * 6.5) / (2 + 11)", []string{"FLOAT:1"}, nil},
	{"(2 * 6.5) / (2 + 11) + (1 + 3) - (1 - 7) - 1", []string{"FLOAT:10"}, nil},
	{"(9 / 3 ) * (1+1.7)", []string{"FLOAT:8"}, nil},
	{"((9 / 3) / 0 )", []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "Divison By Zero"}},
	{" 'abc' * 'xyz' ", []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "Illegal Operation"}},

	// unary operation
	// {"(9 / 3  * -2 )", []string{"FLOAT:-6"}, nil},
	// {"(-2+1)", []string{"INTEGER:-1"}, nil},
}

func TestArthemtics(t *testing.T) {
	for i, Case := range ArthmeticCases {
		name := fmt.Sprintf("case_%02d", i)
		t.Run(name, func(t *testing.T) {
			runner(Case, t)
		})
	}
}
