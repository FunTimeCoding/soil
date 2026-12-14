package unit

import (
	"github.com/funtimecoding/soil/pkg/web/component/strip"
	"github.com/funtimecoding/soil/pkg/web/component/strip/span"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/markup_tester"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"testing"
	"time"
)

func TestStripSpanPerEpisodeTitled(t *testing.T) {
	end := time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)
	start := end.AddDate(0, 0, -30)
	body := web_tester.New(t).Render(
		strip.New(start, end).WithSpans(
			span.New(end.AddDate(0, 0, -3), end.AddDate(0, 0, -2), "alfa"),
			span.New(end.Add(-time.Hour), end, "bravo").Accent(
				constant.BadColor,
			),
		).Node(),
	)
	m := markup_tester.New(t)
	m.AssertCount(3, body, "rect")
	m.AssertCount(1, body, "rect.strip-span-accent")
	m.AssertText("alfa", body, "rect.strip-span:not(.strip-span-accent) title")
	m.AssertAttribute(
		"fill: var(--bad)",
		body,
		"rect.strip-span-accent",
		"style",
	)
}

func TestStripSpanPlacedInWindow(t *testing.T) {
	end := time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)
	start := end.Add(-10 * time.Hour)
	body := web_tester.New(t).Render(
		strip.New(start, end).WithSpans(
			span.New(start.Add(5*time.Hour), start.Add(6*time.Hour), "charlie"),
		).Node(),
	)
	m := markup_tester.New(t)
	m.AssertAttribute("360.0", body, "rect.strip-span", "x")
	m.AssertAttribute("69.6", body, "rect.strip-span", "width")
}

func TestStripSpanClampedAndVisible(t *testing.T) {
	end := time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)
	start := end.Add(-10 * time.Hour)
	body := web_tester.New(t).Render(
		strip.New(start, end).WithSpans(
			span.New(start.Add(-time.Hour), start.Add(-time.Minute), "delta"),
			span.New(end.Add(-time.Second), end, "kilo"),
		).Node(),
	)
	m := markup_tester.New(t)
	m.AssertAttribute("12.0", body, "rect.strip-span:nth-of-type(2)", "x")
	m.AssertAttribute("2.0", body, "rect.strip-span:nth-of-type(2)", "width")
	m.AssertAttribute("2.0", body, "rect.strip-span:nth-of-type(3)", "width")
}

func TestStripTicksLabelled(t *testing.T) {
	end := time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)
	body := web_tester.New(t).Render(
		strip.New(end.AddDate(0, 0, -30), end).Node(),
	)
	m := markup_tester.New(t)
	m.AssertText("Nov 16", body, "text.strip-label")
}

func TestStripTicksBelowBar(t *testing.T) {
	end := time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)
	body := web_tester.New(t).Render(
		strip.New(end.AddDate(0, 0, -30), end).Node(),
	)
	m := markup_tester.New(t)
	m.AssertAttribute("22.0", body, "line.strip-grid", "y1")
	m.AssertAttribute("26.0", body, "line.strip-grid", "y2")
}
