package search

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/common"
)

func Search() {
	p := environment.Required(constant.JiraDefaultProjectNameEnvironment)
	j := common.Jira()
	defer j.Close()
	x := context.Background()
	f := constant.JiraFormat
	searchAndy(x, j, p, f)
	searchOwn(x, j, p)
	searchOwnFull(x, j, p, f)
}
