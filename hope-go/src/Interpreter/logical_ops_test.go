package interpreter

import (
	"fmt"
	"testing"
)

var logicalCases = []testCase{
	{"1 > 0", []string{"Bool:true"}, nil},
	{"1 > 2", []string{"Bool:false"}, nil},
	{"1 >= 1", []string{"Bool:true"}, nil},
	{"1 > 1", []string{"Bool:false"}, nil},
	{"10 < 100", []string{"Bool:true"}, nil},
	{"100 < 10 ", []string{"Bool:false"}, nil},
	{"7 > -7", []string{"Bool:true"}, nil},
	{"17.5 > 17.1", []string{"Bool:true"}, nil},
	{"1 > 0 ", []string{"Bool:true"}, nil},
	{"19 <= 20", []string{"Bool:true"}, nil},
	{"20 <= 10 ", []string{"Bool:false"}, nil},
	{"7 >= -7", []string{"Bool:true"}, nil},
	{"17.5 >= 17.1", []string{"Bool:true"}, nil},
	{"-1 >= -1 ", []string{"Bool:true"}, nil},
	{"not 2 > 1  ", []string{"Bool:false"}, nil},
	{"not not -1 >= -1 ", []string{"Bool:true"}, nil},
	{"not 1", []string{"Bool:false"}, nil},
	{"not 0", []string{"Bool:true"}, nil},
	{"not not not not not 1", []string{"Bool:false"}, nil},
	{"not not not 0", []string{"Bool:true"}, nil},
	{"true and false", []string{"Bool:false"}, nil},
	{"true and true", []string{"Bool:true"}, nil},
	{"false and false", []string{"Bool:false"}, nil},
	{"true or false", []string{"Bool:true"}, nil},
	{"true or true", []string{"Bool:true"}, nil},
	{"false or false", []string{"Bool:false"}, nil},
	{"3 > 2 and 2 > 1", []string{"Bool:true"}, nil},
	{"not 2 > 1 or 22 > 17", []string{"Bool:true"}, nil},
	{"not 2 > 1 and 2 > 1", []string{"Bool:false"}, nil},
	{"(not 2 > 1 & 2 > 1) | not 2 > 1 or 22 > 17", []string{"Bool:true"}, nil},
}

func TestLogical(t *testing.T) {
	for i, Case := range logicalCases {
		name := fmt.Sprintf("case_%02d", i)
		t.Run(name, func(t *testing.T) {
			runner(Case, t)
		})
	}
}
