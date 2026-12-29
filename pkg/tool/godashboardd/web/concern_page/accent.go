package concern_page

import (
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_card"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func accent(c *concern_card.Card) string {
	if len(c.Concerns) == 0 {
		return webConstant.QuietColor
	}

	return webConstant.WarnColor
}
