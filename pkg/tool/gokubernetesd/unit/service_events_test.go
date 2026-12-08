package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/request"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/unit/service_tester"
	"testing"
)

func TestEvents(t *testing.T) {
	s := service_tester.New(t)
	s.AddEvent("default", "Pulled", "pulled image", "Normal", "Pod", "nginx")
	result, e := s.Service().Events(
		context.Background(),
		"test",
		request.Events{Namespace: "default", Limit: 50},
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, result)
	assert.String(t, "Pulled", result[0].Reason)
}

func TestEventsMutedFiltered(t *testing.T) {
	s := service_tester.New(t)
	s.AddEvent(
		"kube-system",
		"DNSConfigForming",
		"nameserver limits",
		"Warning",
		"Pod",
		"calico",
	)
	s.AddEvent(
		"kube-system",
		"Pulled",
		"pulled image",
		"Normal",
		"Pod",
		"coredns",
	)
	s.Mute("DNSConfigForming", "", "")
	result, e := s.Service().Events(
		context.Background(),
		"test",
		request.Events{Namespace: "kube-system", Limit: 50},
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, result)
	assert.String(t, "Pulled", result[0].Reason)
}

func TestEventsMutedIncluded(t *testing.T) {
	s := service_tester.New(t)
	s.AddEvent(
		"kube-system",
		"DNSConfigForming",
		"nameserver limits",
		"Warning",
		"Pod",
		"calico",
	)
	s.AddEvent(
		"kube-system",
		"Pulled",
		"pulled image",
		"Normal",
		"Pod",
		"coredns",
	)
	s.Mute("DNSConfigForming", "", "")
	result, e := s.Service().Events(
		context.Background(),
		"test",
		request.Events{
			Namespace:    "kube-system",
			Limit:        50,
			IncludeMuted: true,
		},
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 2, result)
}
