package service

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/domain/memory_text"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/domain/profile_text"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/service/byte_limit"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/profile"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/profile/completion"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/profile/detail"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
	"slices"
	"strings"
)

func (s *Service) Profile(
	x context.Context,
	topic string,
	scope string,
	t bool,
) (*profile.Result, *detail.Detail, error) {
	if scope == constant.AllScope || scope == constant.DefaultScope {
		return nil, nil, validation.New("scope name is reserved: %s", scope)
	}

	always, e := s.ListFullMemories(x, constant.AlwaysTag, scope)

	if e != nil {
		return nil, nil, fmt.Errorf("load always memories: %w", e)
	}

	alwaysIDs := map[int64]bool{}

	for _, m := range always {
		alwaysIDs[m.Identifier] = true
	}

	allMemories, f := s.ListMemories(x, "", "", scope, true)

	if f != nil {
		return nil, nil, fmt.Errorf("list memories: %w", f)
	}

	childSummaries := map[int64][]memory_record.MemorySummary{}

	for _, m := range allMemories {
		if m.ParentIdentifier != nil {
			childSummaries[*m.ParentIdentifier] = append(
				childSummaries[*m.ParentIdentifier],
				m,
			)
		}
	}

	parentChildren := map[int64][]string{}

	for parent, children := range childSummaries {
		slices.SortStableFunc(
			children,
			func(
				a memory_record.MemorySummary,
				b memory_record.MemorySummary,
			) int {
				return a.Ordinal - b.Ordinal
			},
		)
		names := make([]string, 0, len(children))

		for _, m := range children {
			names = append(names, m.Name)
		}

		parentChildren[parent] = names
	}

	notice := ""
	var completed []client.SearchResult

	if scope == "" {
		results, g := s.ListCompletions(x)

		if n := s.queryNotice(g); n != "" {
			notice = n
		} else {
			completed = results
		}
	}

	var matched []memory_record.SearchResult

	if topic != "" && scope == "" {
		exclude := make([]string, len(always))

		for i, m := range always {
			exclude[i] = fmt.Sprintf("memory/%d", m.Identifier)
		}

		var g error
		matched, g = s.SearchRelevant(x, topic, 20, exclude)

		if n := s.queryNotice(g); n != "" {
			notice = n
		}
	}

	b := byte_limit.New(constant.ProfileByteLimit)

	if notice != "" {
		b.Open("")
		b.Add(notice)
	}

	mark := b.Used()
	b.Open(profile_text.Opening(constant.AlwaysSectionHeading))

	for i := range always {
		if children, found := parentChildren[always[i].Identifier]; found {
			always[i].Children = children
		}

		b.Add(memory_text.AlwaysMemory(&always[i]))
	}

	alwaysBytes := b.Used() - mark
	mark = b.Used()
	b.Open(profile_text.Opening(constant.IndexSectionHeading))
	indexTrimmed := 0
	var index []memory_record.MemorySummary

	for _, m := range allMemories {
		if alwaysIDs[m.Identifier] {
			continue
		}

		if m.ParentIdentifier != nil {
			continue
		}

		if slices.Contains(m.Tags, constant.NoIndexTag) {
			continue
		}

		if children, found := parentChildren[m.Identifier]; found {
			m.Children = children
		}

		if !b.Fit(memory_text.IndexEntry(&m)) {
			indexTrimmed++

			continue
		}

		index = append(index, m)
	}

	indexBytes := b.Used() - mark
	mark = b.Used()
	b.Open(profile_text.Opening(constant.CompletionSectionHeading))
	completionsTrimmed := 0
	var completions []*completion.Completion

	for _, r := range completed {
		name := r.Path

		if i := strings.LastIndex(name, stringsConstant.Slash); i >= 0 {
			name = name[:i]
		}

		body := ""

		if r.Body != nil {
			body = *r.Body
		}

		if !b.Fit(memory_text.Completion(name, body)) {
			completionsTrimmed++

			continue
		}

		completions = append(completions, completion.New(name, body))
	}

	completionBytes := b.Used() - mark
	mark = b.Used()
	b.Open(profile_text.Opening(constant.ImpressionSectionHeading))
	impressionsTrimmed := 0
	var impressions []memory_record.Impression

	if scope == "" {
		latest, g := s.LatestImpressions(x, 10)

		if g == nil {
			for i := range latest {
				if !b.Fit(memory_text.Impression(&latest[i])) {
					impressionsTrimmed++

					continue
				}

				impressions = append(impressions, latest[i])
			}
		}
	}

	impressionBytes := b.Used() - mark
	mark = b.Used()
	b.Open(profile_text.Opening(constant.RelevantSectionHeading))
	relevantTrimmed := 0
	var relevant []memory_record.SearchResult

	for i := range matched {
		if !b.Fit(memory_text.RelevantMemory(&matched[i])) {
			relevantTrimmed++

			continue
		}

		relevant = append(relevant, matched[i])
	}

	relevantBytes := b.Used() - mark
	result := profile.NewResult(
		always,
		index,
		relevant,
		impressions,
		completions,
	).WithNotice(notice)
	result.Text = profile_text.Render(result)

	if !t {
		return result, nil, nil
	}

	d := detail.New()
	d.ByteLimit = constant.ProfileByteLimit
	d.AlwaysBytes = alwaysBytes
	d.IndexBytes = indexBytes
	d.IndexTrimmed = indexTrimmed
	d.CompletionBytes = completionBytes
	d.CompletionsTrimmed = completionsTrimmed
	d.ImpressionBytes = impressionBytes
	d.ImpressionsTrimmed = impressionsTrimmed
	d.RelevantBytes = relevantBytes
	d.RelevantTrimmed = relevantTrimmed
	d.TotalBytes = b.Used()

	return result, d, nil
}
