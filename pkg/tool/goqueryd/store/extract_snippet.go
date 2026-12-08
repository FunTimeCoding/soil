package store

import (
	"fmt"
	soilStrings "github.com/funtimecoding/soil/pkg/strings"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"strings"
)

func ExtractSnippet(
	body string,
	query string,
	chunkPosition int,
) (string, int) {
	if body == "" {
		return "", 0
	}

	searchBody := body
	lineOffset := 0

	if chunkPosition > 0 {
		padding := 100
		start := max(chunkPosition-padding, 0)
		end := min(chunkPosition+constant.ChunkSize+padding, len(body))
		start = soilStrings.AlignRuneStart(body, start)
		end = soilStrings.AlignRuneStart(body, end)
		searchBody = body[start:end]

		if start > 0 {
			lineOffset = strings.Count(body[:start], stringsConstant.Unix)
		}
	}

	lines := strings.Split(searchBody, stringsConstant.Unix)
	terms := extractQueryTerms(query)
	bestLine := 0
	bestScore := -1

	for i, line := range lines {
		lower := strings.ToLower(line)
		score := 0

		for _, term := range terms {
			if strings.Contains(lower, term) {
				score++
			}
		}

		if score > bestScore {
			bestScore = score
			bestLine = i
		}
	}

	start := max(bestLine-2, 0)
	end := min(bestLine+3, len(lines))
	snippet := strings.Join(lines[start:end], stringsConstant.Unix)

	if len(snippet) > constant.SnippetMaxLength {
		cut := soilStrings.AlignRuneStart(snippet, constant.SnippetMaxLength-3)
		snippet = fmt.Sprintf("%s...", snippet[:cut])
	}

	return snippet, lineOffset + bestLine + 1
}
