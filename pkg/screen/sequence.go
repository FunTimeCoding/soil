package screen

import (
	"github.com/funtimecoding/soil/pkg/screen/constant"
	"strings"
)

func (s *Screen) sequence(b []byte) int {
	if len(b) < 2 {
		return 0
	}

	if b[1] != constant.Introducer {
		return 2
	}

	for j := 2; j < len(b); j++ {
		if b[j] < constant.FinalFirst || b[j] > constant.FinalLast {
			continue
		}

		s.control(b[j], strings.Split(string(b[2:j]), ";"))

		return j + 1
	}

	return 0
}
