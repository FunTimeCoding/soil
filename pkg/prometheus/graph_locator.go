package prometheus

import (
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func GraphLocator(
	link *locator.Locator,
	expression string,
) *locator.Locator {
	return link.Copy().Path(constant.Graph).Set(
		constant.Graph0Expression,
		expression,
	)
}
