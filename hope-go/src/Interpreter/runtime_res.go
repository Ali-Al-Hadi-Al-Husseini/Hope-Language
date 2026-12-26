package interpreter

import "fmt"

// Intererpreter result struct that contains errors, result values, and the current value
// and other flags
type RuntimeResult struct {
	Values          []RuntimeResult
	Value           Val
	Err             error
	FuncReturnValue Val
	ShouldContinue  bool
	ShouldBreak     bool
}

// give a string represention of the results values
func (res *RuntimeResult) ResString() []string {
	var resultString []string

	for _, val := range res.Values {
		if len(val.Values) > 1 {
			resultString = append(resultString, fmt.Sprintf("%v", val.ResString()))
		} else {
			switch v := val.Value.(type) {
			case *hpList:
				for _, Lval := range v.Elements {
					if Lval == nil {
						resultString = append(resultString, "<nil>")

					} else {
						resultString = append(resultString, Lval.string())
					}
				}
			default:
				resultString = append(resultString, v.string())

			}
		}
	}
	return resultString
}

// called when interpreting succeeds and values neededs to be added
func (res *RuntimeResult) success(val Val) RuntimeResult {
	res.reset()
	res.Value = val
	res.Values = append(res.Values, RuntimeResult{Value: val})
	return *res
}
func (res *RuntimeResult) reset() {
	res.Value = nil
	res.Err = nil
	res.FuncReturnValue = nil
	res.ShouldContinue = false
	res.ShouldBreak = false
}

// used to register the a new result  flags and value to current result struct
func (res *RuntimeResult) Register(new_res RuntimeResult) Val {
	if new_res.ShouldReturn() {
		res.Err = new_res.Err
	}
	res.FuncReturnValue = new_res.FuncReturnValue
	res.ShouldBreak = new_res.ShouldBreak
	res.ShouldContinue = new_res.ShouldContinue
	return new_res.Value

}

// used to check if we should return immediatly because of an error, return, break, or return statment
func (res *RuntimeResult) ShouldReturn() bool {
	return (res.Err != nil || res.ShouldBreak || res.ShouldContinue || res.FuncReturnValue != nil)

}

func (res *RuntimeResult) successReturn(val Val) RuntimeResult {
	res.reset()
	res.success(val)
	res.FuncReturnValue = val
	return *res
}
func (res *RuntimeResult) successContinue() RuntimeResult {
	res.reset()
	res.ShouldContinue = true
	return *res
}
func (res *RuntimeResult) successBreak() RuntimeResult {
	res.reset()
	res.ShouldBreak = true

	return *res
}

// used when errore are produce to register erro inside the result struct
func (res *RuntimeResult) failure(err error) RuntimeResult {
	res.reset()
	res.Err = err
	return *res
}
