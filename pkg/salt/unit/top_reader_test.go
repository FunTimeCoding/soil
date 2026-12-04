package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/salt/unit/jinja_tester"
	"testing"
)

func TestTopReaderForms(t *testing.T) {
	assert.Strings(
		t,
		[]string{
			"base * compound common",
			"base * compound quoted",
			"prod * compound shared",
			"base web1* compound current",
			"base db[0-9]+ pcre database",
			"prod db[0-9]+ pcre replica",
			"base G@roles:proxy compound proxy [(grains['os'] eq 'Debian')]",
			"base G@roles:cache compound cache [not (grains['os'] eq 'Debian')]",
			"prod worker* compound worker",
		},
		jinja_tester.New(t).TopEntries("top-forms.sls"),
	)
}

func TestTopReaderRefusesUnsupportedEntries(t *testing.T) {
	s := jinja_tester.New(t)

	for name, failure := range map[string]string{
		"top-root-item.sls":     `line 1 column 1: top entry not supported, got "- common"`,
		"top-root-value.sls":    `line 1 column 1: top entry not supported, got "base: common"`,
		"top-target-item.sls":   `line 2 column 3: top entry not supported, got "- 'web*':"`,
		"top-target-scalar.sls": `line 2 column 3: top entry not supported, got "common"`,
		"top-item-scalar.sls":   `line 3 column 5: top entry not supported, got "common"`,
		"top-empty-item.sls":    `line 3 column 5: top entry not supported, got "-"`,
		"top-nested-item.sls":   `line 3 column 5: top entry not supported, got "- subfilter:"`,
	} {
		assert.String(t, failure, s.TopFailure(name))
	}
}
