package alert_page

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func detailLinks(
	a *alert.Alert,
	graph string,
) gomponents.Node {
	var links []gomponents.Node

	if a.Link != "" {
		links = append(links, link(a.Link, "Alertmanager"))
	}

	if graph != "" {
		links = append(links, link(graph, "Prometheus"))
	}

	if a.Runbook != "" && a.Runbook != prometheusConstant.None {
		links = append(links, link(a.Runbook, constant.RunbookLabel))
	}

	if len(links) == 0 {
		return nil
	}

	return html.P(links...)
}
