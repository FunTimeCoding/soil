package commit

import (
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"strconv"
	"strings"
)

func addCompileFailure(
	r *output.Results,
	position string,
	message string,
) {
	text := join.Empty("the rewrite would not compile: ", message)
	parts := strings.Split(position, ":")

	if len(parts) >= 2 {
		if line, e := strconv.Atoi(parts[1]); e == nil {
			for _, c := range r.Entries {
				if c.Path == parts[0] && c.Line == line && c.Text == text {
					return
				}
			}

			r.AddConcern(
				concern.NewLine(
					constant.ConcernCompile,
					text,
					parts[0],
					line,
					"",
					false,
				),
			)

			return
		}
	}

	r.AddConcern(concern.NewFile(constant.ConcernCompile, text, "", false))
}
