package search

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/common"
)

func Search(x context.Context) {
	p := environment.Required(constant.JiraDefaultProjectNameEnvironment)
	j := common.Jira()
	defer j.Close()
	f := constant.JiraFormat
	searchAndy(x, j, p, f)
	searchOwn(x, j, p)
	searchOwnFull(x, j, p, f)
}
