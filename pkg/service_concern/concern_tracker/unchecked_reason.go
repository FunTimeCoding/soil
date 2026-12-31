package concern_tracker

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_tracker/concern_kind"
	"github.com/funtimecoding/soil/pkg/service_concern/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func uncheckedReason(k *concern_kind.Kind) string {
	var result []string

	for _, s := range k.Sources {
		reason, okay := k.Reasons[s]

		if !okay {
			continue
		}

		if s != constant.EmptySource {
			reason = fmt.Sprintf(constant.SourceReasonFormat, s, reason)
		}

		result = append(result, reason)
	}

	return join.CommaSpace(result)
}
