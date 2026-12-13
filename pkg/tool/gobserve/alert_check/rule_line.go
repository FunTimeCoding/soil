package alert_check

import (
	"fmt"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/console/status"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"time"
)

func ruleLine(
	r *client.Rule,
	f *option.Format,
) string {
	name := r.Name

	if f.UseColor {
		name = consoleConstant.Yellow("%s", name)
	}

	s := status.New(f).String(name, r.Group, r.Type)

	if r.State != nil {
		s.String(*r.State)
	}

	s.String(r.Health)

	if r.Duration != nil {
		s.String(fmt.Sprintf("for %s", time.Duration(*r.Duration)*time.Second))
	}

	if r.LastError != nil && *r.LastError != "" {
		s.Line("  Error: %s", *r.LastError)
	}

	return s.Format()
}
