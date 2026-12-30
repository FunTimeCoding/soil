package authority_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"github.com/funtimecoding/soil/pkg/web/component/badge"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
)

func keyBadge(r *record.Record) gomponents.Node {
	place := r.KeyPlace()
	result := badge.New(string(place))

	if place != constant.KeyOffline {
		result.Color(webConstant.OkayColor)
	}

	return result.Node()
}
