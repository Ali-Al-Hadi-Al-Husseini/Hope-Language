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
func (res *RuntimeResult) Register(new_res RuntimeResult) string {
	if res.ShouldReturn() {
		res.Err = new_res.Err
	}
	res.funcReturnValue = new_res.funcReturnValue
	res.loopShouldBreak = new_res.loopShouldBreak
	res.loopShouldContinue = new_res.loopShouldContinue
	return new_res.value

}
func (res *RuntimeResult) ShouldReturn() bool {
	return (res.Err != nil || res.loopShouldBreak || res.loopShouldContinue || res.funcReturnValue != "")

}
