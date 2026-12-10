package panel

import "github.com/funtimecoding/soil/pkg/tool/gografanad/constant"

func (p *Panel) Kind() string {
	switch {
	case p.Stat != "":
		return constant.StatKind
	case p.Table != "":
		return constant.TableKind
	case p.Logs != "":
		return constant.LogsKind
	case p.Series != "":
		return constant.SeriesKind
	}

	return ""
}
