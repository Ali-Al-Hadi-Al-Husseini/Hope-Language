package interpreter

import "fmt"

type RuntimeResult struct {
	Values          []RuntimeResult
	value           Val
	Err             error
	funcReturnValue Val
	ShouldContinue  bool
	ShouldBreak     bool
}

func (res *RuntimeResult) ResString() []string {
	var resultString []string

	for _, val := range res.Values {
		if len(val.Values) > 1 {
			resultString = append(resultString, fmt.Sprintf("%v", val.ResString()))
		} else {
			switch v := val.value.(type) {
			case *hpList:
				for _, Lval := range v.elements {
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
func (res *RuntimeResult) success(val Val) RuntimeResult {
	res.reset()
	res.value = val
	res.Values = append(res.Values, RuntimeResult{value: val})
	return *res
}
func (res *RuntimeResult) reset() {
	res.value = nil
	res.Err = nil
	res.funcReturnValue = nil
	res.ShouldContinue = false
	res.ShouldBreak = false
}
func (res *RuntimeResult) Register(new_res RuntimeResult) Val {
	if new_res.ShouldReturn() {
		res.Err = new_res.Err
	}
	res.funcReturnValue = new_res.funcReturnValue
	res.ShouldBreak = new_res.ShouldBreak
	res.ShouldContinue = new_res.ShouldContinue
	return new_res.value

}
func (res *RuntimeResult) ShouldReturn() bool {
	return (res.Err != nil || res.ShouldBreak || res.ShouldContinue || res.funcReturnValue != nil)

}

func (res *RuntimeResult) successReturn(val Val) RuntimeResult {
	res.reset()
	res.funcReturnValue = val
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
func (res *RuntimeResult) failure(err error) RuntimeResult {
	res.reset()
	res.Err = err
	return *res
}
