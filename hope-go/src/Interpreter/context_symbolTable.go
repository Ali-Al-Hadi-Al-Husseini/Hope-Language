package interpreter

type SymbolTable struct {
	symbols map[string]string
	parent  *SymbolTable
}
