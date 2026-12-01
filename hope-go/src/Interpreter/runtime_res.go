package interpreter

type RuntimeResult struct {
	Values             []string
	value              string
	Err                error
	funcReturnValue    string
	loopShouldContinue bool
	loopShouldBreak    bool
}
