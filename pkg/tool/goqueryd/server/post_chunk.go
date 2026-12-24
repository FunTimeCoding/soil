package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/server"
)

func (s *Server) PostChunk(
	x context.Context,
	r server.PostChunkRequestObject,
) (server.PostChunkResponseObject, error) {
	p := s.service.Preview(x, r.Body.Path, r.Body.Body)
	chunks := make([]server.PreviewChunk, len(p.Chunks))

	for i, c := range p.Chunks {
		chunks[i] = server.PreviewChunk{
			Index:       c.Index,
			FirstLine:   c.FirstLine,
			LastLine:    c.LastLine,
			Bytes:       c.Bytes,
			Tokens:      c.Tokens,
			EmbedTokens: c.EmbedTokens,
			Piece:       c.Piece,
			CutChecked:  c.CutChecked,
			CutLevel:    c.CutLevel,
			CutLines:    lines(c.CutLines),
		}
	}

	sections := make([]server.PreviewSection, len(p.Sections))

	for i, section := range p.Sections {
		sections[i] = convertPreviewSection(section)
	}

	return server.PostChunk200JSONResponse{
		Model:           p.Model,
		Window:          p.Window,
		TokenLimit:      p.TokenLimit,
		EmbedTokenLimit: p.EmbedTokenLimit,
		Chunks:          chunks,
		Sections:        sections,
	}, nil
}
