package break_result

import "github.com/funtimecoding/soil/pkg/tool/gobreak/constant"

func (v *Result) Missed() bool {
	if v.Expect == constant.StatusSurvived {
		return v.Status != constant.StatusSurvived &&
			v.Status != constant.StatusNoCoverage
	}

	return v.Status != constant.StatusKilled &&
		v.Status != constant.StatusPanic &&
		v.Status != constant.StatusTimedOut
}
