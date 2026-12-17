package metric

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/directory"
)

func (s *Service) buildDirectory(
	x context.Context,
	c face.PrometheusClient,
	instance string,
) (*directory.Directory, error) {
	series, e := c.Query(x, constant.DirectoryQuery, s.clock())

	if e != nil {
		return nil, e
	}

	scraped, f := c.TargetsMetadata(x)

	if f != nil {
		return nil, f
	}

	named, g := c.Metadata(x, "")

	if g != nil {
		return nil, g
	}

	users, h := ruleUsers(x, c)

	if h != nil {
		return nil, h
	}

	used, missed := s.source.Usage(x, instance)
	missed = append(missed, sourceUsers(x, c, used, users)...)
	targets := assemble(series, indexScraped(scraped), named, users)

	if i, okay := s.inventory.Find(instance); okay && i.Prometheus != nil {
		mark(targets, i.Prometheus)
	}

	return directory.New(targets, missed), nil
}
