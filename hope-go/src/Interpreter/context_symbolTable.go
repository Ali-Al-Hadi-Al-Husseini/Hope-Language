package interpreter

import position "github.com/Ali-Al-Hadi-Al-Husseini/Hope-Language/hope-go/src/Position"

// a wrapper around go map to link the map to a parent and create custom methods
type SymbolTable struct {
	Symbols map[string]Val
	Parent  *SymbolTable
}

// made to be used when i need to check that a key ia also available  in parent table
func (tab *SymbolTable) Get(key string) (Val, bool) {

	parent := tab
	for parent != nil {
		val, ok := parent.Symbols[key]
		if ok {
			return val, true
		}
		parent = parent.Parent

	}
	return nil, false

}

func (tab *SymbolTable) Set(key string, val Val) {
	tab.Symbols[key] = val
}
func (tab *SymbolTable) Remove(key string) {
	delete(tab.Symbols, key)
}
func (tab *SymbolTable) Has(key string) bool {
	_, ok := tab.Symbols[key]
	return ok
}

// a wrraper around table to save postion and display name
type Context struct {
	Display string
	Pos     *position.Position
	Table   *SymbolTable
}
