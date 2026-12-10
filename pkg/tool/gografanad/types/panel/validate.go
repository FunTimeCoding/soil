package panel

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
)

func (p *Panel) Validate() error {
	kinds := 0

	for _, title := range []string{p.Stat, p.Table, p.Logs, p.Series} {
		if title != "" {
			kinds++
		}
	}

	if kinds != 1 {
		return fmt.Errorf(
			"panel wants exactly one kind of stat, table, logs or series: %d given",
			kinds,
		)
	}

	if p.Query == "" {
		return fmt.Errorf("panel without query: %s", p.Title())
	}

	if len(p.Columns) > 0 && p.Kind() != constant.TableKind {
		return fmt.Errorf("columns on a panel not a table: %s", p.Title())
	}

	if _, okay := constant.Widths[p.Width]; p.Width != "" && !okay {
		return fmt.Errorf(
			"width not quarter, third, half or full: %s: %s",
			p.Title(),
			p.Width,
		)
	}

	if p.Legend != "" && p.Kind() != constant.SeriesKind {
		return fmt.Errorf("legend on a panel not a series: %s", p.Title())
	}

	return nil
}
