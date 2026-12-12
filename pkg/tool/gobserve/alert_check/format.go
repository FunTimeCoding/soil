package alert_check

import (
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	alertOption "github.com/funtimecoding/soil/pkg/tool/gobserve/alert_check/option"
)

func format(o *alertOption.Alert) *option.Format {
	result := consoleConstant.ColorFormat.Copy()

	if o.Copyable {
		result.Tag(consoleConstant.TagCopyable)
	}

	if o.Fingerprint {
		result.Tag(consoleConstant.TagFingerprint)
	}

	if o.Extended {
		result.Extended()
	}

	return result
}
