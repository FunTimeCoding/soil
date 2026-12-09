package ordered_map

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/markup/ordered_map/entry"
	"go.yaml.in/yaml/v4"
)

func (m *OrderedMap) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("ordered map wants a mapping: line %d", value.Line)
	}

	var result OrderedMap

	for i := 0; i+1 < len(value.Content); i += 2 {
		result = append(
			result,
			entry.New(value.Content[i].Value, value.Content[i+1].Value),
		)
	}

	*m = result

	return nil
}
