package goatlassian

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	"github.com/funtimecoding/soil/pkg/monitor/report"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/client"
	"time"
)

func printOpenIssues(
	v []*client.JiraIssue,
	all bool,
) {
	r := report.New()

	for _, i := range report.Trim(v, r, all, monitorConstant.GoJira) {
		var create *time.Time

		if i.Created != nil {
			if t, e := time.Parse(time.RFC3339, *i.Created); e == nil {
				create = &t
			}
		}

		link := ""

		if i.Link != nil {
			link = *i.Link
		}

		r.AddItem(
			monitorConstant.GoJira,
			monitorConstant.GoJira.StringIdentifier(i.Key),
			soil.Warning,
			i.Summary,
			link,
			create,
		)
	}

	r.Print()
}
