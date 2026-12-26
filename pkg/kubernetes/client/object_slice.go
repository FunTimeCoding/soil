package client

import "k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

func objectSlice(
	o map[string]any,
	path ...string,
) ([]map[string]any, error) {
	raw, _, e := unstructured.NestedSlice(o, path...)

	if e != nil {
		return nil, e
	}

	var result []map[string]any

	for _, r := range raw {
		if v, okay := r.(map[string]any); okay {
			result = append(result, v)
		}
	}

	return result, nil
}
