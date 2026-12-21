package unstructured_object

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func ExtractStatus(u *unstructured.Unstructured) string {
	kind := u.GetKind()

	switch kind {
	case "Pod":
		return ExtractPodStatus(u)
	}

	status, _, e := unstructured.NestedMap(u.Object, "status")
	errors.Panic(e)

	if status == nil {
		return ""
	}

	readyReplicas, okay, f := unstructured.NestedInt64(
		u.Object,
		"status",
		"readyReplicas",
	)
	errors.Panic(f)

	if okay {
		replicas, _, g := unstructured.NestedInt64(
			u.Object,
			"status",
			"replicas",
		)
		errors.Panic(g)

		return fmt.Sprintf("%d/%d ready", readyReplicas, replicas)
	}

	phase, okay, f := unstructured.NestedString(u.Object, "status", "phase")
	errors.Panic(f)

	if okay {
		return phase
	}

	conditions, okay, f := unstructured.NestedSlice(
		u.Object,
		"status",
		"conditions",
	)
	errors.Panic(f)

	if okay {
		for _, raw := range conditions {
			condition, okay := raw.(map[string]any)

			if !okay {
				continue
			}

			if condition["type"] == "Ready" {
				if condition["status"] == "True" {
					return "Ready"
				}

				return "NotReady"
			}
		}
	}

	specType, okay, f := unstructured.NestedString(u.Object, "spec", "type")
	errors.Panic(f)

	if okay {
		return specType
	}

	return ""
}
