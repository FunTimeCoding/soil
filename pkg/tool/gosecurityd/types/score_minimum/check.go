package score_minimum

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
)

func (m Minimum) Check() error {
	if m >= 0 && float64(m) <= constant.HighestScore {
		return nil
	}

	return validation.New("score outside 0 to 10: %v", float64(m))
}
