package issue

import (
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/face"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/check/issue/option"
	"github.com/funtimecoding/soil/pkg/console"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/monitor"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
)

func Check(
	o *option.Issue,
	c face.JiraClient,
) {
	elements := collect(c, o)

	if o.Notation {
		printNotation(elements, o)

		return
	}

	f := constant.JiraFormat

	if o.Copyable {
		f.Tag(consoleConstant.TagCopyable)
	}

	for _, e := range elements {
		console.Line(e.Format(f))
	}

	if len(elements) == 0 {
		monitor.NoRelevant(monitorConstant.GoJira.Plural)
	}
}
