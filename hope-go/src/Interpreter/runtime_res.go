package interpreter

type RuntimeResult struct {
	Values             []string
	value              string
	Err                error
	funcReturnValue    string
	loopShouldContinue bool
	loopShouldBreak    bool
}

func (res *RuntimeResult) reset() {
	res.value = ""
	res.Err = nil
	res.funcReturnValue = ""
	res.loopShouldContinue = false
	res.loopShouldBreak = false
}
