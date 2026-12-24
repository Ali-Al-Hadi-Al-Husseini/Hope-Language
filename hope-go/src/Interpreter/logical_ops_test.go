package interpreter

import (
	"fmt"
	"testing"
)

var logicalCases = []testCase{

	{"1 > 0", []string{"BOOL:true"}, nil},
	{"1 > 2", []string{"BOOL:false"}, nil},
	{"1 >= 1", []string{"BOOL:true"}, nil},
	{"1 > 1", []string{"BOOL:false"}, nil},
	{"10 < 100", []string{"BOOL:true"}, nil},
	{"100 < 10 ", []string{"BOOL:false"}, nil},
	{"17.5 > 17.1", []string{"BOOL:true"}, nil},
	{"1 > 0 ", []string{"BOOL:true"}, nil},
	{"19 <= 20", []string{"BOOL:true"}, nil},
	{"20 <= 10 ", []string{"BOOL:false"}, nil},
	{"17.5 >= 17.1", []string{"BOOL:true"}, nil},

	{"true and false", []string{"BOOL:false"}, nil},
	{"true and true", []string{"BOOL:true"}, nil},
	{"false and false", []string{"BOOL:false"}, nil},
	{"true or false", []string{"BOOL:true"}, nil},
	{"true or true", []string{"BOOL:true"}, nil},
	{"false or false", []string{"BOOL:false"}, nil},
	{"3 > 2 and 2 > 1", []string{"BOOL:true"}, nil},
	{"not 1", []string{"BOOL:false"}, nil},
	{"not 0", []string{"BOOL:true"}, nil},
	{"not 2 > 1 or 22 > 17", []string{"BOOL:true"}, nil},
	{"not 2 > 1 and 2 > 1", []string{"BOOL:false"}, nil},
	{"(not 2 > 1 & 2 > 1) | not 2 > 1 or 22 > 17", []string{"BOOL:true"}, nil},
	{"7 >= -7", []string{"BOOL:true"}, nil},
	{"7 > -7", []string{"BOOL:true"}, nil},
	{"7 != -7", []string{"BOOL:true"}, nil},
	{"7 == -7", []string{"BOOL:false"}, nil},

	{"-1 >= -1 ", []string{"BOOL:true"}, nil},
	{"not 2 > 1  ", []string{"BOOL:false"}, nil},
	{"not not -1 >= -1 ", []string{"BOOL:true"}, nil},

	{"not not not not not 1", []string{"BOOL:false"}, nil},
	{"not not not 0", []string{"BOOL:true"}, nil},
}

func TestLogical(t *testing.T) {
	for i, Case := range logicalCases {
		name := fmt.Sprintf("case_%02d", i)
		t.Run(name, func(t *testing.T) {
			runner(Case, t)
		})
	}
}
