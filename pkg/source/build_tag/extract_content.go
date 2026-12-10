package build_tag

import "bytes"

func ExtractContent(content []byte) []string {
	return extract(bytes.NewReader(content))
}
