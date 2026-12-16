package label

import (
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/label_value"
)

func allowRefusal(
	key string,
	value string,
) error {
	if key != constant.AllowLabel || len(label_value.Parse(value)) == 0 {
		return nil
	}

	return forbidden.Format(constant.LabelUserOwned, key)
}
