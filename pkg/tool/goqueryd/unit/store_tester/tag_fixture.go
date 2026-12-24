package store_tester

import "github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"

func (o *Tester) tagFixture() {
	o.t.Helper()
	directory := o.t.TempDir()
	o.WriteFixture(directory, "alfa.md", "# Alfa\n\nKeyword quasar.\n")
	o.WriteFixture(directory, "bravo.md", "# Bravo\n\nKeyword quasar.\n")
	o.WriteFixture(directory, "charlie.md", "# Charlie\n\nKeyword quasar.\n")
	o.AddCollection("test", directory, constant.DefaultGlob)
	o.Index("test")
	o.SetMetadata(
		"test",
		"alfa.md",
		map[string][]string{
			constant.FixtureTagKey:    {constant.FixtureBuildValue, "groom"},
			constant.FixtureAuthorKey: {"one"},
		},
	)
	o.SetMetadata(
		"test",
		"bravo.md",
		map[string][]string{
			constant.FixtureTagKey:    {constant.FixtureBuildValue},
			constant.FixtureAuthorKey: {"two"},
		},
	)
	o.SetMetadata(
		"test",
		"charlie.md",
		map[string][]string{
			constant.FixtureTagKey:    {"groom"},
			constant.FixtureAuthorKey: {"one"},
		},
	)
}
