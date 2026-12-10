package export

import (
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/dashboard"
	"go.yaml.in/yaml/v4"
)

func Dump(d *dashboard.Dashboard) (string, error) {
	b, e := yaml.Dump(
		d,
		yaml.WithIndent(2),
		yaml.WithCompactSeqIndent(true),
		yaml.WithLineWidth(-1),
	)

	return string(b), e
}
