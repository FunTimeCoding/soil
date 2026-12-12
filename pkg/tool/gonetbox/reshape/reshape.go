package reshape

import "encoding/json"

func Reshape(content []byte) ([]byte, error) {
	var schema map[string]any

	if e := json.Unmarshal(content, &schema); e != nil {
		return nil, e
	}

	subset(schema)
	singleBodies(schema)
	dropFailures(schema)
	fix(schema)
	prune(schema)

	return json.Marshal(schema)
}
