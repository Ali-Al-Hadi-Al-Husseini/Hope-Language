package parser

// ParserResult carries the outcome of a parsing step: a node or an error,
// plus token counts used for error priority and backtracking.

type ParserResult struct {
	Err              error
	Node             Node
	lastAdvanceCount int // zero only if nothing has been consumed or registered
	advanceCount     int // total tokens consumed by this rule
	reverseCount     int // tokens to rewind after a failed TryRegister
}

// RegisterAdvancement records that the parser consumed one token.
func (res *ParserResult) RegisterAdvancement() {
	res.lastAdvanceCount += 1
	res.advanceCount += 1
}

// Register merges a sub-rule's result into this one, adding its token count
// and taking its error, and returns its node.
func (res *ParserResult) Register(newResult ParserResult) Node {
	res.lastAdvanceCount = newResult.advanceCount
	res.advanceCount += newResult.advanceCount

	if newResult.Err != nil {
		res.Err = newResult.Err
	}
	return newResult.Node
}

// Succses marks the rule as successful with the given node.
func (res *ParserResult) Succses(node Node) *ParserResult {
	res.Node = node
	return res
}

// Failure records err. An existing error is kept if progress was made,
// since the deeper error is usually more specific.
func (res *ParserResult) Failure(err error) *ParserResult {
	if res.Err == nil || res.lastAdvanceCount == 0 {
		res.Err = err
	}
	return res
}

// TryRegister is for optional rules. If the sub-rule failed, its error is
// returned to the caller but not stored, so the parser can backtrack.
// Otherwise it behaves like Register.
func (res *ParserResult) TryRegister(newRes ParserResult) (Node, error) {
	if newRes.Err != nil {
		res.reverseCount = res.advanceCount
		return newRes.Node, newRes.Err
	}
	return res.Register(newRes), nil
}
