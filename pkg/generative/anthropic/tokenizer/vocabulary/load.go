package vocabulary

import (
	"context"
	"encoding/json"
)

func Load(
	x context.Context,
	home string,
) (*Vocabulary, error) {
	content, e := readCached(home)

	if e != nil {
		content, e = download(x, home)

		if e != nil {
			return nil, e
		}
	}

	var v Vocabulary

	if f := json.Unmarshal(content, &v); f != nil {
		return nil, f
	}

	return &v, nil
}
