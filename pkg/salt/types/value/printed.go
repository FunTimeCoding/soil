package value

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"math"
	"strconv"
	"strings"
)

func (v *Value) Printed() (string, bool) {
	switch v.Kind {
	case constant.ValueKindString:
		return v.Text, true
	case constant.ValueKindBoolean:
		if v.Boolean {
			return constant.TrueTitle, true
		}

		return constant.FalseTitle, true
	case constant.ValueKindNone:
		return constant.NoneTitle, true
	case constant.ValueKindNumber:
		if v.Integer {
			return strconv.FormatInt(int64(v.Number), 10), true
		}

		switch {
		case math.IsInf(v.Number, 1):
			return "inf", true
		case math.IsInf(v.Number, -1):
			return "-inf", true
		case math.IsNaN(v.Number):
			return "nan", true
		}

		text := strconv.FormatFloat(v.Number, 'g', -1, 64)

		if !strings.ContainsAny(text, ".e") {
			text = join.Empty(text, ".0")
		}

		return text, true
	}

	return "", false
}
