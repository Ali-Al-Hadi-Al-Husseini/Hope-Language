package interpreter

import position "github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/Position"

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

func (tab *SymbolTable) Set(key string, val string) {
	tab.symbols[key] = val
}
func (tab *SymbolTable) Remove(key string) {
	delete(tab.symbols, key)
}
func (tab *SymbolTable) Has(key string) bool {
	_, ok := tab.symbols[key]
	return ok
}

type Context struct {
	Display string
	Pos     *position.Position
	Table   *SymbolTable
}
