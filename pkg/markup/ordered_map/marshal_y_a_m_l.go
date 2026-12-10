package ordered_map

import "go.yaml.in/yaml/v4"

func (m OrderedMap) MarshalYAML() (any, error) {
	result := &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle}

	for _, e := range m {
		result.Content = append(
			result.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: e.Key},
			&yaml.Node{Kind: yaml.ScalarNode, Value: e.Value},
		)
	}

	return result, nil
}
