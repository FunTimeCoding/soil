package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/service_tester"
	"testing"
)

func TestReferencesLeaveHiddenMemoriesOut(t *testing.T) {
	b := base.New(t, service_tester.WithHiddenTag("private"))

	for name, tags := range map[string]string{
		"alfa":  "shared",
		"bravo": "shared,private",
	} {
		b.Tools().MustCallTool(
			constant.SaveMemory,
			map[string]any{
				constant.MemoryName: name,
				constant.Content: join.Empty(
					"Run `tmp/_session/",
					name,
					"/probe.go`.",
				),
				constant.Description: "a test",
				constant.Tags:        tags,
			},
		)
	}

	references, e := b.MemoryClient().GetReferences(
		t.Context(),
		[]string{"tmp/"},
	)
	assert.NoError(t, e)
	assert.Count(t, 1, references)
	assert.String(t, "alfa", references[0].Name)
	assert.String(t, "tmp/_session/alfa/probe.go", references[0].Path)
}
