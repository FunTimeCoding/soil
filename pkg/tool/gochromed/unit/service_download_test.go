package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/chromium/protocol/mock_protocol"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/unit/service_tester"
	"os"
	"path/filepath"
	"testing"
)

func TestDownloadWritesResourceUnderGivenName(t *testing.T) {
	o := service_tester.New(t)
	o.Chromium.AddTab(
		"alfa",
		"Habituation of female sexual arousal",
		"https://alfa.example/laan1995.pdf",
	)
	p := mock_protocol.New()
	p.SetResource([]byte("%PDF-1.3\nbody"))
	o.Chromium.SetPage("alfa", p)
	v, e := o.Service().Download(
		t.Context(),
		selector.New("alfa", "", ""),
		"arousal habituation.pdf",
	)
	assert.FatalOnError(t, e)
	assert.String(t, "arousal habituation.pdf", filepath.Base(v.Path))
	assert.Integer(t, 13, v.Size)
	assert.String(t, "application/pdf", v.MediaType)
	b, f := os.ReadFile(v.Path)
	assert.FatalOnError(t, f)
	assert.Bytes(t, []byte("%PDF-1.3\nbody"), b)
}

func TestDownloadWithoutNameTakesLastLocatorSegment(t *testing.T) {
	o := service_tester.New(t)
	o.Chromium.AddTab(
		"alfa",
		"Multinational survey",
		"https://alfa.example/storage/dace/waldinger2005.pdf?view=FitH",
	)
	p := mock_protocol.New()
	p.SetResource([]byte("%PDF-1.4\n"))
	o.Chromium.SetPage("alfa", p)
	v, e := o.Service().Download(t.Context(), selector.New("alfa", "", ""), "")
	assert.FatalOnError(t, e)
	assert.String(t, "waldinger2005.pdf", filepath.Base(v.Path))
}

func TestDownloadWithoutNameDecodesLocatorEscape(t *testing.T) {
	o := service_tester.New(t)
	o.Chromium.AddTab(
		"alfa",
		"Habituation",
		"file:///shelf/arousal%20habituation.pdf",
	)
	p := mock_protocol.New()
	p.SetResource([]byte("%PDF-1.3\n"))
	o.Chromium.SetPage("alfa", p)
	v, e := o.Service().Download(t.Context(), selector.New("alfa", "", ""), "")
	assert.FatalOnError(t, e)
	assert.String(t, "arousal habituation.pdf", filepath.Base(v.Path))
}

func TestDownloadReportsBlockPageMediaTypeUnderPdfName(t *testing.T) {
	o := service_tester.New(t)
	o.Chromium.AddTab(
		"alfa",
		"Are you a robot?",
		"https://alfa.example/laan1995.pdf",
	)
	p := mock_protocol.New()
	p.SetResource(
		[]byte("<!DOCTYPE html><html><body>Are you a robot? No</body></html>"),
	)
	o.Chromium.SetPage("alfa", p)
	v, e := o.Service().Download(
		t.Context(),
		selector.New("alfa", "", ""),
		"arousal habituation.pdf",
	)
	assert.FatalOnError(t, e)
	assert.String(t, "text/html; charset=utf-8", v.MediaType)
}

func TestDownloadTakesPageOverIframeSharingLocator(t *testing.T) {
	o := service_tester.New(t)
	o.Chromium.AddIframe(
		"frame",
		"laan1995.pdf",
		"https://alfa.example/laan1995.pdf",
	)
	o.Chromium.AddTab(
		"document",
		"laan1995.pdf",
		"https://alfa.example/laan1995.pdf",
	)
	frame := mock_protocol.New()
	frame.SetResource([]byte("<!DOCTYPE html><html></html>"))
	o.Chromium.SetPage("frame", frame)
	page := mock_protocol.New()
	page.SetResource([]byte("%PDF-1.3\n"))
	o.Chromium.SetPage("document", page)
	v, e := o.Service().Download(
		t.Context(),
		selector.New("", "", "laan1995.pdf"),
		"arousal habituation.pdf",
	)
	assert.FatalOnError(t, e)
	assert.String(t, "application/pdf", v.MediaType)
}

func TestDownloadWithoutNameOrLocatorSegmentFails(t *testing.T) {
	o := service_tester.New(t)
	o.Chromium.AddTab("alfa", "Shelf", "https://alfa.example/")
	p := mock_protocol.New()
	p.SetResource([]byte("%PDF-1.3\n"))
	o.Chromium.SetPage("alfa", p)
	_, e := o.Service().Download(t.Context(), selector.New("alfa", "", ""), "")
	assert.True(t, not_found.Is(e))
}
