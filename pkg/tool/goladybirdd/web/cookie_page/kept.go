package cookie_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/types/profile_domain"
	"github.com/funtimecoding/soil/pkg/web/component/action"
	"github.com/funtimecoding/soil/pkg/web/component/badge"
	"maragu.dev/gomponents"
)

func kept(d *profile_domain.Domain) gomponents.Node {
	if d.KeepingEntry != "" {
		return badge.New(d.KeepingEntry).Quiet().Node()
	}

	return action.New(constant.CookieKeepPath, fmt.Sprintf("Keep %s", d.Parent)).
		Hidden(constant.DomainField, d.Parent).
		Small().
		Node()
}
