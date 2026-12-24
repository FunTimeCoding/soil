package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/component/chip"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"testing"
)

func TestChipIsSpanLinkOrButton(t *testing.T) {
	assert.String(
		t,
		`<span class="chip">alfa</span>`,
		web_tester.New(t).Render(chip.New("alfa").Node()),
	)
	assert.String(
		t,
		`<a href="/bravo" class="chip charlie" style="--chip-color: #3d9970">bravo<small>healthy</small></a>`,
		web_tester.New(t).Render(
			chip.New("bravo").
				Link("/bravo").
				Kind("charlie").
				Color("#3d9970").
				Content(html.Small(gomponents.Text("healthy"))).
				Node(),
		),
	)
}

func TestToggleChipIsPressableButtonCarryingItsHooks(t *testing.T) {
	assert.String(
		t,
		`<button type="button" aria-pressed="true" class="chip toggle active" title="charlie help" data-tag="charlie" onclick="toggleTag(this)">charlie</button>`,
		web_tester.New(t).Render(
			chip.New("charlie").
				Toggle(true).
				Title("charlie help").
				Dataset(constant.FixtureTag, "charlie").
				ClickScript("toggleTag(this)").
				Node(),
		),
	)
	assert.StringContains(
		t,
		`aria-pressed="false" class="chip toggle"`,
		web_tester.New(t).Render(chip.New("delta").Toggle(false).Node()),
	)
}

func TestCurrentLinkChipCarriesActiveLookAndMark(t *testing.T) {
	assert.String(
		t,
		`<a href="/golf" class="chip active" aria-current="true">golf</a>`,
		web_tester.New(t).Render(
			chip.New("golf").Link("/golf").Current().Node(),
		),
	)
}
