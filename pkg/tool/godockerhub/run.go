package godockerhub

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/docker/face"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"github.com/funtimecoding/soil/pkg/tool/godockerhub/constant"
)

func Run(
	c face.DockerHubClient,
	image string,
) {
	tags := c.MustTags(image)
	limit := len(tags)

	if limit > constant.MaxDisplay {
		limit = constant.MaxDisplay
	}

	for _, t := range tags[:limit] {
		updated := ""

		if t.LastUpdated != nil {
			updated = t.LastUpdated.Format(timeConstant.DateMinute)
		}

		console.Format("%-40s %s\n", t.Name, updated)
	}
}
