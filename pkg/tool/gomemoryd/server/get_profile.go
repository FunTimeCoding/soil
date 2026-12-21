package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/domain/profile_text"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/profile"
)

func (s *Server) GetProfile(
	x context.Context,
	r server.GetProfileRequestObject,
) (server.GetProfileResponseObject, error) {
	topic := ""

	if r.Params.Topic != nil {
		topic = *r.Params.Topic
	}

	showDetail := r.Params.Detail != nil && *r.Params.Detail
	result, d, e := s.service.Profile(x, topic, "", showDetail)

	if e != nil {
		return server.GetProfile500JSONResponse(*s.answer(x, e)), nil
	}

	visible := profile.NewResult(
		s.visibleMemories(result.Always),
		s.visibleSummaries(result.Index),
		s.visibleSearchResults(result.Relevant),
		result.Impressions,
		result.Completions,
	).WithNotice(result.Notice)
	visible.Text = profile_text.Render(visible)
	response := server.GetProfile200JSONResponse{
		Text:   visible.Text,
		Always: make([]server.ProfileMemory, 0, len(visible.Always)),
		Index:  make([]server.ProfileSummary, 0, len(visible.Index)),
	}

	for _, m := range visible.Always {
		entry := server.ProfileMemory{
			Identifier:  int(m.Identifier),
			Name:        m.Name,
			Content:     m.Content,
			Description: m.Description,
			Type:        m.Type,
			CreateTime:  m.CreateTime,
			UpdateTime:  m.UpdateTime,
			IsActive:    m.IsActive,
		}

		if len(m.Tags) > 0 {
			entry.Tags = &m.Tags
		}

		response.Always = append(response.Always, entry)
	}

	if len(visible.Relevant) > 0 {
		relevant := make([]server.ProfileSearchResult, 0, len(visible.Relevant))

		for _, r := range visible.Relevant {
			entry := server.ProfileSearchResult{
				Identifier:  int(r.Identifier),
				Name:        r.Name,
				Content:     r.Content,
				Description: r.Description,
				Type:        r.Type,
				UpdateTime:  r.UpdateTime,
				Rank:        float32(r.Rank),
			}

			if len(r.Tags) > 0 {
				entry.Tags = &r.Tags
			}

			relevant = append(relevant, entry)
		}

		response.Relevant = &relevant
	}

	for _, m := range visible.Index {
		entry := server.ProfileSummary{
			Identifier:  int(m.Identifier),
			Name:        m.Name,
			Description: m.Description,
			Type:        m.Type,
			UpdateTime:  m.UpdateTime,
		}

		if len(m.Tags) > 0 {
			entry.Tags = &m.Tags
		}

		if len(m.Children) > 0 {
			entry.Children = &m.Children
		}

		response.Index = append(response.Index, entry)
	}

	if len(result.Impressions) > 0 {
		impressions := make(
			[]server.ProfileImpression,
			0,
			len(result.Impressions),
		)

		for _, i := range result.Impressions {
			impressions = append(
				impressions,
				server.ProfileImpression{
					Identifier: int(i.Identifier),
					Content:    i.Content,
					Source:     i.Source,
					CreateTime: i.CreateTime,
				},
			)
		}

		response.Impressions = &impressions
	}

	if len(result.Completions) > 0 {
		completions := make(
			[]server.ProfileCompletion,
			0,
			len(result.Completions),
		)

		for _, c := range result.Completions {
			completions = append(
				completions,
				server.ProfileCompletion{
					SessionName: c.SessionName,
					Body:        c.Body,
				},
			)
		}

		response.Completions = &completions
	}

	if d != nil {
		response.Detail = &server.ProfileDetail{
			ByteLimit:          d.ByteLimit,
			AlwaysBytes:        d.AlwaysBytes,
			IndexBytes:         d.IndexBytes,
			IndexTrimmed:       d.IndexTrimmed,
			CompletionBytes:    d.CompletionBytes,
			CompletionsTrimmed: d.CompletionsTrimmed,
			ImpressionBytes:    d.ImpressionBytes,
			ImpressionsTrimmed: d.ImpressionsTrimmed,
			RelevantBytes:      d.RelevantBytes,
			RelevantTrimmed:    d.RelevantTrimmed,
			TotalBytes:         d.TotalBytes,
			Hidden: len(result.Always) - len(visible.Always) +
				len(result.Index) - len(visible.Index) +
				len(result.Relevant) - len(visible.Relevant),
		}
	}

	return response, nil
}
