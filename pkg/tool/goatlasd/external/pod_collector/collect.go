package pod_collector

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/pod"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/domain/host_index"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/kubernetes_key"
	"time"
)

func (c *Collector) Collect(
	q context.Context,
	s *host_index.Index,
) ([]*workload.Workload, error) {
	var pods []*pod.Pod
	e := c.guard.Attempt(
		q,
		func(y context.Context) error {
			var f error
			pods, f = c.kubernetes.Pods(y, nil)

			return f
		},
	)

	if e != nil {
		return nil, e
	}

	var result []*workload.Workload
	seen := map[kubernetes_key.Key]bool{}
	now := time.Now()
	unresolved := map[string]bool{}

	for _, p := range pods {
		node := p.Raw.Spec.NodeName

		if node == "" {
			continue
		}

		where, okay := s.Resolve(node)

		if !okay {
			if !unresolved[node] {
				unresolved[node] = true
				c.logger.Plain(constant.KubernetesNodeUnresolvedFormat, node)
			}

			continue
		}

		k := kubernetes_key.Key{
			Scope: p.Raw.Namespace,
			Name:  ApplicationName(p),
			Node:  node,
		}

		if seen[k] {
			continue
		}

		seen[k] = true
		result = append(
			result,
			workload.New(
				constant.SourceKubernetes,
				constant.KindService,
				k.Scope,
				k.Name,
				*where,
				now,
			),
		)
	}

	return result, nil
}
