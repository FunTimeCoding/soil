package vocabulary

import "encoding/json"

func Load(home string) (*Vocabulary, error) {
	content, e := readCached(home)

	if e != nil {
		content, e = download(home)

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
