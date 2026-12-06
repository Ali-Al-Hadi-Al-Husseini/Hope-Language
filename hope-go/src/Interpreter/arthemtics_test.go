package interpreter

import (
	"fmt"
	"testing"

	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/LangErr"
)

var ArthmeticCases = []testCase{
	{"(2+1)", []string{"int:3"}, nil},
	{"(7 * 2)", []string{"int:14"}, nil},
	{"(7 * 3)", []string{"int:21"}, nil},
	{"(3 / 3)", []string{"float:1"}, nil},
	{"(9 / 3 )", []string{"float:3"}, nil},
	{"(9 / 3  + 1)", []string{"float:4"}, nil},
	{"(6 / 3  + 2 )", []string{"float:4"}, nil},
	{"(9 / 3  * 2 )", []string{"float:6"}, nil},
	{"(9 / 3  - 1)", []string{"float:2"}, nil},
	{"(6 / 3  - 2 )", []string{"float:0"}, nil},
	{"((9 / 3)  * 0 )", []string{"float:0"}, nil},
	{"(3 / 3) * (1 + 3)", []string{"float:4"}, nil},
	{"(9 / 3) * (2 * 5) ", []string{"float:30"}, nil},
	{"(1 + 3) - (1 - 7)", []string{"int:10"}, nil},
	{"(2 * 6.5) / (2 + 11)", []string{"float:1"}, nil},
	{"(2 * 6.5) / (2 + 11) + (1 + 3) - (1 - 7) - 1", []string{"float:10"}, nil},
	{"(9 / 3 ) * (1+1.7)", []string{"float:8.100000000000001"}, nil},
	{"((9 / 3) / 0 )", []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "Divison By Zero"}},
	{" 'abc' * 'xyz' ", []string{}, &LangErr.LangError{Name: "RunTimeError", Details: "Illegal Operation"}},

	// unary operation
	// {"(9 / 3  * -2 )", []string{"float:-6"}, nil},
	// {"(-2+1)", []string{"int:-1"}, nil},
}

func TestArthemtics(t *testing.T) {
	for i, Case := range ArthmeticCases {
		name := fmt.Sprintf("case_%02d", i)
		t.Run(name, func(t *testing.T) {
			runner(Case, t)
		})
	}
}
