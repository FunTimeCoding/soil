package alert_page

import (
	"fmt"
	"github.com/docker/go-units"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	soilTime "github.com/funtimecoding/soil/pkg/time"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/web/component/badge"
	"github.com/funtimecoding/soil/pkg/web/component/card"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"time"
)

func alertCard(
	a *alert.Alert,
	now time.Time,
) gomponents.Node {
	result := card.New(a.Name).
		Identifier(monitorConstant.GoAlert.StringIdentifier(a.Fingerprint)).
		Preserve().
		Accent(accent(a.Severity)).
		Subtitle(subtitle(a.Labels))
	result.Link(DetailPath(a.Fingerprint))

	if a.Start != nil {
		result.Meta(
			fmt.Sprintf(
				"since %s · %s",
				soilTime.FormatCompact(*a.Start),
				units.HumanDuration(now.Sub(*a.Start)),
			),
		)
	}

	if a.Summary != "" && a.Summary != prometheusConstant.None {
		result.Meta(a.Summary)
	}

	badges := []gomponents.Node{
		badge.New(a.Severity).Color(accent(a.Severity)).Node(),
	}

	if len(a.SilencedBy()) > 0 {
		badges = append(badges, badge.New(constant.Silenced).Quiet().Node())
	}

	if len(a.InhibitedBy()) > 0 {
		badges = append(badges, badge.New(constant.Inhibited).Quiet().Node())
	}

	result.State(badge.Row(badges...))

	if a.Runbook != "" && a.Runbook != prometheusConstant.None {
		result.Footer(
			html.A(
				html.Href(a.Runbook),
				gomponents.Text(constant.RunbookLabel),
			),
		)
	}

	if !a.Suppressed() {
		result.Footer(silenceButtons(a.Fingerprint)...)
	}

	return result.Node()
}
