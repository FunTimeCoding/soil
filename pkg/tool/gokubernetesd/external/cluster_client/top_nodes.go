package cluster_client

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/domain/quantity_text"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/node_capacity"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/response"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
	"sort"
	"strings"
)

func (c *Client) TopNodes(x context.Context) ([]response.NodeMetrics, error) {
	metrics, f := c.Dynamic().Resource(constant.MetricsNodeGVR).List(
		x,
		v1.ListOptions{},
	)

	if f != nil {
		if strings.Contains(
			f.Error(),
			"could not find the requested resource",
		) {
			return nil, not_configured.Format(
				"metrics API not available - install metrics-server",
			)
		}

		return nil, refusal.Classify(f)
	}

	nodes, g := c.Clientset().CoreV1().Nodes().List(x, v1.ListOptions{})

	if g != nil {
		return nil, refusal.Classify(g)
	}

	allocatable := make(map[string]*node_capacity.NodeCapacity)

	for _, n := range nodes.Items {
		cpu := n.Status.Allocatable.Cpu()
		memory := n.Status.Allocatable.Memory()
		allocatable[n.Name] = node_capacity.New(
			cpu.MilliValue(),
			memory.Value(),
		)
	}

	result := []response.NodeMetrics{}

	for _, item := range metrics.Items {
		name := item.GetName()
		usage, _ := item.Object["usage"].(map[string]any)

		if usage == nil {
			continue
		}

		cpuRaw, _ := usage["cpu"].(string)
		memRaw, _ := usage["memory"].(string)
		cpuMillis := quantity_text.QuantityMillis(cpuRaw)
		memBytes := quantity_text.QuantityBytes(memRaw)
		entry := response.NodeMetrics{
			Name:   name,
			CPU:    quantity_text.MilliCores(cpuMillis),
			Memory: quantity_text.MiB(memBytes),
		}

		if cap, okay := allocatable[name]; okay {
			if cap.CpuMillis > 0 {
				entry.CPUPercent = fmt.Sprintf(
					"%d%%",
					cpuMillis*100/cap.CpuMillis,
				)
			}

			if cap.MemoryBytes > 0 {
				entry.MemoryPercent = fmt.Sprintf(
					"%d%%",
					memBytes*100/cap.MemoryBytes,
				)
			}
		}

		result = append(result, entry)
	}

	sort.Slice(
		result,
		func(i, j int) bool {
			return result[i].Name < result[j].Name
		},
	)

	return result, nil
}
