package diff_report

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_revision"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/entry"
)

func New(
	source *symbol_revision.Revision,
	target *symbol_revision.Revision,
) *Report {
	before := keySymbols(source.Symbols)
	after := keySymbols(target.Symbols)
	pairs := samePairs(before, after)
	pairs = append(pairs, namePairs(before, after)...)
	pairs = append(pairs, receiverPairs(before, after, pairs)...)
	pairs = append(pairs, packagePairs(before, after, pairs)...)
	pairs = append(pairs, shapePairs(before, after, moves(pairs))...)
	mapping := moves(pairs)
	var result []*entry.Entry

	for _, p := range pairs {
		p.Class = classify(p, mapping)
		result = append(result, p)
	}

	result = append(result, leftovers(before, after)...)
	sortEntries(result)

	return &Report{
		Entries:        result,
		SourceUnparsed: source.Unparsed,
		TargetUnparsed: target.Unparsed,
	}
}
