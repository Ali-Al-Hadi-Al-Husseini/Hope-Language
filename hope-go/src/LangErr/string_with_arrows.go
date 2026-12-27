package LangErr

import (
	"strings"

	position "github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/Position"
)

func StringWithArrows(text string, startPos position.Position, endPos position.Position) string {
	var result strings.Builder

	// +1 skips the newline itself; also gives 0 when there is none (-1 + 1)
	lineStart := lastIndexBefore(text, "\n", startPos.Idx) + 1
	lineCount := endPos.Line - startPos.Line + 1

	for i := 0; i < lineCount; i++ {
		lineEnd := indexFrom(text, "\n", lineStart)
		if lineEnd < 0 {
			lineEnd = len(text)
		}
		line := text[lineStart:lineEnd]

		colStart := 0
		if i == 0 {
			colStart = clampNonNegative(startPos.Idx - lineStart)
		}

		colEnd := len(line)
		if i == lineCount-1 {
			colEnd = endPos.Idx - lineStart
		}

		if i > 0 {
			result.WriteString("\n")
		}
		result.WriteString(strings.ReplaceAll(line, "\t", " "))
		result.WriteString("\n")
		result.WriteString(strings.Repeat(" ", colStart))
		result.WriteString(strings.Repeat("^", clampNonNegative(colEnd-colStart)))

		if lineEnd == len(text) {
			break
		}
		lineStart = lineEnd + 1
	}

	return result.String()
}

func lastIndexBefore(text, sep string, before int) int {
	if before < 0 {
		before = 0
	}
	if before > len(text) {
		before = len(text)
	}
	return strings.LastIndex(text[:before], sep)
}

func indexFrom(text, sep string, start int) int {
	if start < 0 {
		start = 0
	}
	if start > len(text) {
		return -1
	}
	i := strings.Index(text[start:], sep)
	if i < 0 {
		return -1
	}
	return i + start
}

func clampNonNegative(n int) int {
	if n < 0 {
		return 0
	}
	return n
}
