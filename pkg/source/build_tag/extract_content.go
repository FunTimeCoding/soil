package build_tag

import "bytes"

func ExtractContent(content []byte) []string {
	return extractFrom(bytes.NewReader(content))
}
