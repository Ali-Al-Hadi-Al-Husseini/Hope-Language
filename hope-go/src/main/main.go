package main

import (
	"bytes"
	"fmt"
	"os"
	"unicode/utf8"

	interpreter "github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/Interpreter"
	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/lexer"
	"github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/parser"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hope <filetoread.txt>")
		os.Exit(1)
	}

	fileName := os.Args[1]
	data, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading %s: %v\n", fileName, err)
		os.Exit(1)
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	if !utf8.Valid(data) {
		fmt.Fprintln(os.Stderr, "Warning: file contains invalid UTF-8 sequences")
	}
	code := string(data)

	tokenizer := lexer.CreateLexer(fileName, code)
	tokens, err := tokenizer.Tokenize()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err.Error())
		os.Exit(1)
	}

	parser := parser.CreateParser(tokens)
	ast := parser.Parse()
	if ast.Err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", ast.Err.Error())
		os.Exit(1)
	}

	interp := interpreter.CreateInterPreter()
	result := interp.Visit(ast.Node, interp.GlobalContext)
	if result.Err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", result.Err.Error())
		os.Exit(1)
	}
}
