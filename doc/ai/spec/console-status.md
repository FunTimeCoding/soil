# Console Status Spec

How entities render for the command line: one line of pipe-separated values,
built with `pkg/console/status`, with optional indented detail lines below.
Read it before writing an entity's `Format` or a command's output. The
example is `pkg/gitlab/job/`.

## Entities

Every entity renders itself with `Format(f *option.Format) string` in
`format.go`, composing one private formatter per field, each in its own
`format_<field>.go`. From `pkg/gitlab/job/format.go`:

```go
func (j *Job) Format(f *option.Format) string {
	s := status.New(f)

	if f.HasTag(consoleConstant.TagIdentifier) {
		s.Integer64(j.Identifier)
	}

	s.String(j.formatName(f))

	if f.HasTag(consoleConstant.TagProject) {
		s.String(j.formatProject())
	}

	s.String(j.formatUser(), j.formatDate(f), j.formatConcern(f))
	s.DetailLink(j.Link, "GitLab", "")

	return s.RawList(j.Raw).Format()
}
```

A field formatter colors only when `f.UseColor`, shortens when `f.UseCompact`,
and checks `f.HasTag(...)` for the parts that are optional:

```go
func (j *Job) formatName(f *option.Format) string {
	if f.UseColor {
		return consoleConstant.Cyan("%s", j.Name)
	}

	return j.Name
}
```

A missing value renders its fallback constant, in yellow when colored so the
reader sees the data is missing. Fallbacks live in the domain's
`<path>/constant/` (`entity-wrapper.md`). An entity printed through
`console.Print` also implements `Meta()`, which completes `face.Formattable`.

## Building the line

`status.New(f)` starts the line, and `String`, `Integer` and their siblings add
its values, skipping empty strings. `TagLine(tag, ...)` adds a detail line
shown only when that tag is on; `Line` and `Lines` add extended lines, shown
only when the format is `Extended()`. `RawList(entity.Raw)` ends the line and
shows the upstream object when the format asks for raw output.

Every link goes through `DetailLink(url, label, prefix)`, which renders it to
suit the format:

| Format | Link renders as |
|--------|-----------------|
| default | the short label, clickable in the terminal |
| `TagMarkdown` | a Markdown link on its own line, after the prefix |
| `TagCopyable` | the plain URL on its own line, after the prefix |

## Formats

Tags are the `Tag*` constants in `pkg/console/constant`. They switch tag lines
on and select modes such as `TagMarkdown` and `TagCopyable`.

A domain's base format lives in its `<path>/constant/` package, built from
`consoleConstant.ColorFormat` or `ExtendedColorFormat`:

```go
Format      = consoleConstant.ColorFormat.Copy()
CheckFormat = Format.Copy().Tag(consoleConstant.TagProject)
```

A command copies a format before changing it -
`constant.Format.Copy().Tag(consoleConstant.TagDense)` - because the
domain's format is shared by every caller.

The format travels as an argument, from the command through `Format(f)` to
each field formatter, and is not stored on an entity; only `constant`
variables and command-level variables hold one.
