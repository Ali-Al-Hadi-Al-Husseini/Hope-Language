package parser

type ParserResult struct {
	Err              error
	Node             Node
	lastAdvanceCount int
	advanceCount     int
	reverseCount     int
}

func (res *ParserResult) RegisterAdvancement() {
	res.lastAdvanceCount += 1
	res.advanceCount += 1
}

func (res *ParserResult) Register(newResult ParserResult) Node {
	res.lastAdvanceCount = newResult.advanceCount
	res.advanceCount += newResult.advanceCount

	if newResult.Err != nil {
		res.Err = newResult.Err
	}
	return newResult.Node
}

func (res *ParserResult) Succses(node Node) *ParserResult {
	res.Node = node
	return res
}

func (res *ParserResult) Failure(err error) *ParserResult {
	if res.Err == nil || res.lastAdvanceCount == 0 {
		res.Err = err
	}
	return res
}

func (res *ParserResult) TryRegister(newRes ParserResult) (Node, error) {
	if newRes.Err != nil {
		res.reverseCount = res.advanceCount
		return newRes.Node, newRes.Err
	}
	return res.Register(newRes), nil
}
