package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/document_projection"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/client_tester"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/projection_tester"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/service_tester"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func TestServedProjectionSendsOnlyWhatChanged(t *testing.T) {
	s := service_tester.New(t).Served()
	o := projection_tester.New(
		t,
		client_tester.New(t, s.Address(webConstant.RootPath)),
	)
	alfa := projection_tester.Note("own/alfa", "# Alfa\n\nzulu quasar.\n")
	bravo := projection_tester.Note("own/bravo", "bravo quasar")
	first := o.Reconcile(alfa, bravo)
	assert.Count(t, 0, first.Failures)
	assert.Integer(t, 2, first.Pushed)
	second := o.Reconcile(alfa, bravo)
	assert.Count(t, 0, second.Failures)
	assert.Integer(t, 2, second.Current)
	assert.Integer(t, 0, second.Pushed+second.Swept)
	bravo.Body = "bravo pulsar"
	third := o.Reconcile(alfa, bravo)
	assert.Count(t, 0, third.Failures)
	assert.Integer(t, 1, third.Pushed)
	assert.Integer(t, 1, third.Current)
	last := o.Reconcile(alfa)
	assert.Count(t, 0, last.Failures)
	assert.Integer(t, 1, last.Swept)
	assert.Integer(t, 0, o.Reconcile(alfa).Swept)
}

func TestProjectionPushesChangedAndRemovedMetadata(t *testing.T) {
	o := projection_tester.New(t, mock_client.New())
	d := projection_tester.Note("own/alfa", "quasar")
	assert.Integer(t, 1, o.Reconcile(d).Pushed)
	d.Metadata[constant.Description] = []string{"pulsar notes"}
	assert.Integer(t, 1, o.Reconcile(d).Pushed)
	delete(d.Metadata, constant.Description)
	assert.Integer(t, 1, o.Reconcile(d).Pushed)
	assert.Integer(t, 1, o.Reconcile(d).Current)
}

func TestProjectionSweepsOnlyOwnedDocument(t *testing.T) {
	m := mock_client.New()
	o := projection_tester.New(t, m)
	stranger := projection_tester.Note("stranger/alfa", "not ours to judge")
	assert.Integer(
		t,
		2,
		o.Reconcile(stranger, projection_tester.Note("own/alfa", "quasar")).Pushed,
	)
	assert.Integer(t, 1, o.Reconcile().Swept)
	assert.Count(t, 1, m.Deleted)
	assert.String(t, "own/alfa", m.Deleted[0].Path)
}

func TestProjectionRestoresLostDocument(t *testing.T) {
	m := mock_client.New()
	o := projection_tester.New(t, m)
	d := projection_tester.Note("own/alfa", "quasar")
	assert.Integer(t, 1, o.Reconcile(d).Pushed)
	_, e := m.DeleteDocument(
		t.Context(),
		&client.DeleteDocumentParams{Collection: "notes", Path: "own/alfa"},
	)
	assert.NoError(t, e)
	assert.Integer(t, 1, o.Reconcile(d).Pushed)
}

func TestProjectionPassEndsAtOutage(t *testing.T) {
	m := mock_client.New()
	m.PushFailure = map[string]error{"own/alfa": outage_tester.RefusedDial()}
	r := projection_tester.New(t, m).Reconcile(
		projection_tester.Note("own/alfa", "quasar"),
		projection_tester.Note("own/bravo", "quasar"),
	)
	assert.Count(t, 1, r.Failures)
	assert.True(t, unavailable.Is(r.Failures[0]))
	assert.False(t, r.Complete)
	assert.Count(t, 0, m.Pushed)
}

func TestProjectionPassOutlivesRefusedDocument(t *testing.T) {
	m := mock_client.New()
	m.PushFailure = map[string]error{"own/alfa": validation.New("refused")}
	r := projection_tester.New(t, m).Reconcile(
		projection_tester.Note("own/alfa", "quasar"),
		projection_tester.Note("own/bravo", "quasar"),
	)
	assert.Count(t, 1, r.Failures)
	assert.Integer(t, 1, r.Pushed)
	assert.True(t, r.Complete)
}

func TestProjectionSweepsNothingWhenListingFails(t *testing.T) {
	m := mock_client.New()
	o := projection_tester.New(t, m)
	m.Failure = validation.New("refused")
	r := o.Reconcile(projection_tester.Note("own/alfa", "quasar"))
	assert.Count(t, 1, r.Failures)
	assert.False(t, r.Complete)
	assert.Count(t, 0, m.Pushed)
	assert.Count(t, 0, m.Deleted)
}

func TestProjectionReadsEveryPageOfItsListing(t *testing.T) {
	o := projection_tester.New(t, mock_client.New())
	var documents []*document_projection.Document

	for i := range constant.ListPage + 1 {
		documents = append(
			documents,
			projection_tester.Note(fmt.Sprintf("own/%d", i), "quasar"),
		)
	}

	assert.Integer(t, len(documents), o.Reconcile(documents...).Pushed)
	assert.Integer(t, len(documents), o.Reconcile(documents...).Current)
}
