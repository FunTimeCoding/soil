package transcript

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/session"
	"github.com/funtimecoding/soil/pkg/strings/shorten"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/writer"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"os"
	"path/filepath"
	"strings"
)

func (s *Service) ExportSession(x context.Context, i *session.Session) (string, error) {
	o, found, e := s.store.FindSession(x, i.Identifier)

	if e != nil {
		return "", e
	}

	alias := ""

	if found {
		alias = o.AliasValue()
	}

	messages := s.Messages(i.Identifier)
	created := parseTimestamp(i.Timestamp)
	d := filepath.Join(
		s.exportPath,
		created.Format("2006"),
		created.Format("01"),
	)
	slug := alias

	if slug == "" {
		slug = i.Slug
	}

	if slug == "" {
		slug = shorten.Prefix(i.Identifier, 8)
	}

	name := fmt.Sprintf(
		"%s-%s.md",
		created.Format(timeConstant.DateYear),
		strings.ReplaceAll(strings.ToLower(slug), " ", "-"),
	)
	var b strings.Builder
	writer.Print(&b, "---\n")
	writer.Print(&b, "session: %s\n", i.Identifier)

	if alias != "" {
		writer.Print(&b, "alias: %s\n", alias)
	}

	if i.Slug != "" {
		writer.Print(&b, "slug: %s\n", i.Slug)
	}

	writer.Print(&b, "created: %s\n", created.Format(timeConstant.DateYear))
	writer.Print(&b, "---\n\n")

	for _, m := range messages {
		if m.Text == "" || m.IsMeta {
			continue
		}

		writer.Print(&b, "## %s\n\n%s\n\n", m.Role, m.Text)
	}

	system.MakeDirectory(d)
	path := filepath.Join(d, name)

	if f := os.WriteFile(path, []byte(b.String()), 0644); f != nil {
		return "", f
	}

	return path, nil
}
