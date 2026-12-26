package grafana_dashboard

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/panel"
)

func importPanel(p *request.Panel) (*panel.Panel, []string) {
	kind := panelKind(p.Type)

	if kind == "" {
		return nil, []string{
			fmt.Sprintf(
				"%s: kind %s not in the format, left out",
				p.Title,
				p.Type,
			),
		}
	}

	if len(p.Targets) == 0 || p.Targets[0].Expression == "" {
		return nil, []string{fmt.Sprintf("%s: no query, left out", p.Title)}
	}

	result := panel.New(p.Targets[0].Expression)
	setTitle(result, kind, p.Title)
	var dropped []string

	if len(p.Targets) > 1 {
		dropped = append(
			dropped,
			fmt.Sprintf(
				"%s: %d queries, only the first kept",
				p.Title,
				len(p.Targets),
			),
		)
	}

	if kind == constant.SeriesKind {
		result.Legend = p.Targets[0].Legend
	}

	if expected := expectedSource(kind); p.Datasource != nil &&
		p.Datasource.Type != "" && p.Datasource.Type != expected {
		dropped = append(
			dropped,
			fmt.Sprintf(
				"%s: reads %s where the format reads %s",
				p.Title,
				p.Datasource.Type,
				expected,
			),
		)
	}

	if p.FieldConfiguration != nil && p.FieldConfiguration.Defaults != nil {
		result.Unit = p.FieldConfiguration.Defaults.Unit
		thresholds, notes := panelThresholds(
			p.Title,
			p.FieldConfiguration.Defaults,
		)
		result.Thresholds = thresholds
		dropped = append(dropped, notes...)
	}

	width, notes := panelWidth(p, kind)
	result.Width = width
	dropped = append(dropped, notes...)

	if kind == constant.TableKind {
		columns, more := panelColumns(p.Title, p.Transformations)
		result.Columns = columns
		dropped = append(dropped, more...)
	} else if len(p.Transformations) > 0 {
		dropped = append(
			dropped,
			fmt.Sprintf("%s: transformations not kept", p.Title),
		)
	}

	return result, dropped
}
