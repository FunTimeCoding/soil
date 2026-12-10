package thresholds

import (
	"go.yaml.in/yaml/v4"
	"strconv"
)

func (t Thresholds) MarshalYAML() (any, error) {
	result := &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle}

	for _, c := range t.Colors() {
		result.Content = append(
			result.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: c},
			&yaml.Node{
				Kind:  yaml.ScalarNode,
				Value: strconv.FormatFloat(t[c], 'f', -1, 64),
			},
		)
	}

	return result, nil
}
