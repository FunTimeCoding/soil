package profile_text

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/domain/memory_text"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/profile"
)

func Render(result *profile.Result) string {
	var section []string

	if result.Notice != "" {
		section = append(section, result.Notice)
	}

	if len(result.Always) > 0 {
		body := make([]string, 0, len(result.Always))

		for i := range result.Always {
			body = append(body, memory_text.AlwaysMemory(&result.Always[i]))
		}

		section = append(
			section,
			sectionText(constant.AlwaysSectionHeading, body),
		)
	}

	if len(result.Index) > 0 {
		body := make([]string, 0, len(result.Index))

		for i := range result.Index {
			body = append(body, memory_text.IndexEntry(&result.Index[i]))
		}

		section = append(
			section,
			sectionText(constant.IndexSectionHeading, body),
		)
	}

	if len(result.Relevant) > 0 {
		body := make([]string, 0, len(result.Relevant))

		for i := range result.Relevant {
			body = append(body, memory_text.RelevantMemory(&result.Relevant[i]))
		}

		section = append(
			section,
			sectionText(constant.RelevantSectionHeading, body),
		)
	}

	if len(result.Impressions) > 0 {
		body := make([]string, 0, len(result.Impressions))

		for i := range result.Impressions {
			body = append(body, memory_text.Impression(&result.Impressions[i]))
		}

		section = append(
			section,
			sectionText(constant.ImpressionSectionHeading, body),
		)
	}

	if len(result.Completions) > 0 {
		body := make([]string, 0, len(result.Completions))

		for _, c := range result.Completions {
			body = append(body, memory_text.Completion(c.SessionName, c.Body))
		}

		section = append(
			section,
			sectionText(constant.CompletionSectionHeading, body),
		)
	}

	return join.NewLine(section)
}
