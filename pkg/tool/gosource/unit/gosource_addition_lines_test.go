package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosource"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
	"testing"
)

func TestAdditionLinesPrintOneLinePerConcern(t *testing.T) {
	assert.Strings(
		t,
		[]string{
			"pkg/clock/clock.go:5: func (*example/pkg/clock.Clock).Start()",
			"pkg/use/run.go: Start: passed x",
			"dropped satisfaction",
		},
		gosource.AdditionLines(
			client.AdditionResponse{
				Concerns: []client.CheckConcern{
					{
						Path: "pkg/clock/clock.go",
						Line: 5,
						Text: "func (*example/pkg/clock.Clock).Start()",
					},
					{Path: "pkg/use/run.go", Text: "Start: passed x"},
					{Text: "dropped satisfaction"},
				},
			},
		),
	)
}
