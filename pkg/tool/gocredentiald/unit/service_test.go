package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	keepassConstant "github.com/funtimecoding/soil/pkg/keepass/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/unit/database_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/unit/service_tester"
	"path/filepath"
	"testing"
)

func TestListAndSearch(t *testing.T) {
	s := service_tester.New(t, database_tester.New(t).Write()).Service()
	assert.Count(t, 3, s.List())
	found := s.Search("forge")
	assert.Count(t, 1, found)
	assert.String(t, "Forge", found[0].Title)
	assert.String(t, "Root", found[0].Path)
}

func TestGetMasksPassword(t *testing.T) {
	s := service_tester.New(t, database_tester.New(t).Write()).Service()
	entry := s.Get(s.Search("forge")[0].Identifier)
	assert.FatalNotNil(t, entry)
	assert.String(t, "•••", entry.Fields[constant.PasswordKey])
	assert.String(t, "•••", entry.Fields[constant.NotesKey])
	assert.String(t, "•••", entry.Fields["Extra"])
	assert.String(t, "alfa", entry.Fields[keepassConstant.UserNameKey])
	assert.String(t, "https://forge.example", entry.Fields[constant.LocatorKey])
}

func TestRevealedFieldList(t *testing.T) {
	path := database_tester.New(t).Write()
	s := service_tester.New(
		t,
		path,
		service_tester.WithRevealed("Extra"),
	).Service()
	entry := s.Get(s.Search("forge")[0].Identifier)
	assert.String(t, "extra-value", entry.Fields["Extra"])
	assert.String(t, "•••", entry.Fields[constant.NotesKey])
	assert.String(t, "•••", entry.Fields[constant.PasswordKey])
}

func TestRevealPassword(t *testing.T) {
	s := service_tester.New(t, database_tester.New(t).Write()).Service()
	password, found := s.Reveal(s.Search("forge")[0].Identifier)
	assert.True(t, found)
	assert.String(t, "hunter2", password)
}

func TestUpdatePersistsAcrossReopen(t *testing.T) {
	path := database_tester.New(t).Write()
	s := service_tester.New(t, path).Service()
	identifier := s.Search("forge")[0].Identifier
	assert.FatalOnError(
		t,
		s.Update(
			identifier,
			map[string]string{constant.PasswordKey: "changed"},
		),
	)
	reopened := service_tester.New(t, path).Service()
	password, found := reopened.Reveal(identifier)
	assert.True(t, found)
	assert.String(t, "changed", password)
	backups, e := filepath.Glob(join.Empty(path, ".*.bak"))
	assert.FatalOnError(t, e)
	assert.Count(t, 1, backups)
}

func TestCreateAndDelete(t *testing.T) {
	path := database_tester.New(t).Write()
	s := service_tester.New(t, path).Service()
	identifier, e := s.Create(
		"Root",
		"Fresh",
		map[string]string{
			keepassConstant.UserNameKey: "new",
			constant.PasswordKey:        "p",
		},
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 4, s.List())
	assert.FatalOnError(t, s.Delete(identifier))
	assert.Count(t, 3, s.List())
}

func TestMove(t *testing.T) {
	path := database_tester.New(t).Write()
	s := service_tester.New(t, path).Service()
	identifier := s.Search("forge")[0].Identifier
	assert.FatalOnError(t, s.Move(identifier, "Root/Environment"))
	assert.String(t, "Root/Environment", s.Search("forge")[0].Path)
}

func TestAudit(t *testing.T) {
	s := service_tester.New(t, database_tester.New(t).Write()).Service()
	report := s.Audit(3)
	assert.Count(t, 1, report.Stale)
	assert.String(t, "Ancient", report.Stale[0].Title)
}

func TestHostEntriesMatchExactHost(t *testing.T) {
	v := service_tester.New(t, database_tester.New(t).Write())
	v.Entry("Gate", "https://Gate.Example/sign-in")
	v.Entry("Bare", "gate.example")
	v.Entry("Parent", "example")
	v.Entry("Other", "https://other.example")
	entries, e := v.Service().HostEntries("GATE.example")
	assert.FatalOnError(t, e)
	assert.Count(t, 2, entries)
	assert.String(t, "Gate", entries[0].Title)
	assert.String(t, "Bare", entries[1].Title)
}

func TestHostEntriesWithoutMatchEmpty(t *testing.T) {
	s := service_tester.New(t, database_tester.New(t).Write()).Service()
	entries, e := s.HostEntries("nothing.example")
	assert.FatalOnError(t, e)
	assert.NotNil(t, entries)
	assert.Count(t, 0, entries)
}

func TestHostEntriesLocatorValidation(t *testing.T) {
	s := service_tester.New(t, database_tester.New(t).Write()).Service()
	_, e := s.HostEntries("https://forge.example")
	assert.True(t, validation.Is(e))
	_, f := s.HostEntries("")
	assert.True(t, validation.Is(f))
}

func TestLoadGroup(t *testing.T) {
	s := service_tester.New(t, database_tester.New(t).Write()).Service()
	group := s.LoadGroup("example")
	assert.NotNil(t, group)
	assert.String(t, "example.test", group["EXAMPLE_HOST"])
	assert.String(t, "token-value", group["EXAMPLE_TOKEN"])
	assert.Count(t, 2, group)
	assert.Nil(t, s.LoadGroup("missing"))
}
