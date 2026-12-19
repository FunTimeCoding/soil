package check

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	soilStrings "github.com/funtimecoding/soil/pkg/strings"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"github.com/funtimecoding/soil/pkg/system/run"
	"strings"
)

func diskFull(x context.Context) {
	output := run.New().Start(x, "df", "-h")

	for _, line := range split.NewLine(output)[1:] {
		p := strings.Fields(line)

		if len(p) < 4 {
			continue
		}

		u := soilStrings.MustToInteger(strings.TrimSuffix(p[len(p)-2], "%"))
		point := p[0]

		if u == 100 {
			console.Format("Disk full: %s", point)
		} else if u > 90 {
			console.Format("Disk almost full: %s", point)
		}
	}
}
