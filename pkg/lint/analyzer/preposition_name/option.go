package preposition_name

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/segment"
	"go/types"
)

func option(o types.Object) bool {
	if segment.Segments(o.Name())[0] != constant.OptionSegment {
		return false
	}

	f, okay := o.(*types.Func)

	if !okay {
		return false
	}

	s := f.Type().(*types.Signature)

	return functionalOption(s) || builder(s) || derived(s)
}
