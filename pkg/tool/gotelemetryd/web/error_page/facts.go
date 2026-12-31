package error_page

import (
	"github.com/funtimecoding/soil/pkg/time"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/error_issue"
	"github.com/funtimecoding/soil/pkg/web/component/fact"
	"maragu.dev/gomponents"
	"strconv"
)

func Facts(i *error_issue.Issue) gomponents.Node {
	return fact.New().
		Row("Service", i.Service).
		Row("Version", i.Report.Version).
		Row("Host", i.Report.Host).
		Row("Level", i.Level).
		Row("Count", strconv.FormatInt(i.Count, 10)).
		Row("First", time.FormatCompact(i.FirstTime)).
		Row("Last", time.FormatCompact(i.LastTime)).
		Node()
}
