package metric

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
)

func (s *Service) buildDirectory(
	x context.Context,
	c face.PrometheusClient,
) ([]*target.Target, error) {
	series, e := c.Query(constant.DirectoryQuery, s.clock())

	if e != nil {
		return nil, e
	}

	scraped, f := c.TargetsMetadata(x)

	if f != nil {
		return nil, f
	}

	named, g := c.Metadata("")

	if g != nil {
		return nil, g
	}

	users, h := ruleUsers(x, c)

	if h != nil {
		return nil, h
	}

	return assemble(series, indexScraped(scraped), named, users), nil
}
