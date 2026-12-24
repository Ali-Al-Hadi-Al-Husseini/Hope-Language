package main

import (
	"bytes"
	"fmt"
	"os"
	"unicode/utf8"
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

}
