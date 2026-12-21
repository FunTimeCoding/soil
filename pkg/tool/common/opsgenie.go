package common

import (
	atlassianConstant "github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/alert/alert_enricher"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/alert/detail"
	"github.com/funtimecoding/soil/pkg/mail_address"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"github.com/funtimecoding/soil/pkg/strings/split/key_value"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func Opsgenie() *opsgenie.Client {
	result := opsgenie.NewEnvironment().Set(
		alert_enricher.New().Add(
			prometheusConstant.HighMemoryUsage,
			prometheusConstant.EntityMemory,
			prometheusConstant.CategoryHigh,
		),
	)

	if s := environment.Optional(atlassianConstant.OpsgenieTeamEnvironment); s != "" {
		for _, pair := range split.Semicolon(s) {
			if len(pair) == 0 {
				continue
			}

			k, v := key_value.Comma(pair)

			if len(k) == 0 || len(v) == 0 {
				continue
			}

			result.TeamKey(k, v)
		}
	} else {
		result.TeamKey("Infinite Loopsies", "INF")
	}

	result.ShortUser(mail_address.LocalPart)
	result.DescriptionToName(
		func(s string) string {
			return s
		},
	)
	result.TagToTeam(
		func(s []string) string {
			return ""
		},
	)
	result.ParseDescription(
		func(s string) *detail.Prometheus {
			return detail.New()
		},
	)

	return result
}
