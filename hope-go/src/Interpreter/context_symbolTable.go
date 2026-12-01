package interpreter

type SymbolTable struct {
	symbols map[string]string
	parent  *SymbolTable
}

func (tab *SymbolTable) Get(key string) (string, bool) {

	parent := tab
	for parent != nil {
		val, ok := parent.symbols[key]
		if ok {
			return val, true
		}
		parent = parent.parent

	}
	return "", false

}
