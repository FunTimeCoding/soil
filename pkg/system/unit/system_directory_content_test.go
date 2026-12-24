package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/join"
	"testing"
)

func TestDirectoryContent(t *testing.T) {
	assert.Strings(
		t,
		[]string{
			"backrest",
			"board",
			"claude",
			"disk",
			"grafana",
			"hypertext",
			"inspection",
			"license",
			"limit",
			"markdown",
			"netbox_schema",
			"notation",
			"salt",
			"search",
			"vulnerability",
			"wiki",
		},
		system.DirectoryContent(
			join.Absolute(
				system.MarkerDirectory(
					system.WorkDirectory(),
					gitConstant.Directory,
				),
				constant.FixturePath,
			),
		),
	)
}
