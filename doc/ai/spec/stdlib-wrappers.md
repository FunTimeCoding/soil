# Stdlib Wrappers

Common stdlib calls have panicking wrappers in soil, so failures go through
`errors.PanicOnError` without an error check at every call site. Read it when
reaching for a filesystem, JSON, time, web or process call. Only `exec.Command`
is enforced by a lint; for the rest, this list is where the wrappers are found.

## Filesystem

`pkg/system` wraps the common calls:

| Stdlib | Wrapper |
|--------|---------|
| `os.Open`, `os.Create` | `system.Open`, `system.Create` |
| `os.MkdirAll` | `system.MakeDirectory` |
| `os.ReadDir` | `system.ReadDirectory` |
| `os.Stat`, `f.Stat()` | `system.Stat`, `system.FileStat` |
| `filepath.Rel` | `system.RelativePath` |
| `io.Copy` | `system.Copy` |
| `os.Rename` | `system.Move` |
| `os.RemoveAll`, `os.Remove` | `system.Remove`, `system.RemoveFile` |
| `r.ReadString('\n')` | `system.ReadLine` |
| `tar.FileInfoHeader` | `system.TarWriteHeader` |

Reading a file comes in two kinds. `ReadBytes(base, name)` and
`ReadFile(base, name)` read under a root that `name` can't leave, and return
the error; `MustReadBytes` and `MustReadFile` panic instead.
`MustReadBytesUnsafe(path)` and `MustReadFileUnsafe(path)` take any path, for a
path the caller was handed.

`system.ReadAll` is for generic readers; an HTTP response body goes through
`requester.Bytes`, which returns `unreadable_body` when the body breaks off.
`system.ReplaceFile` writes beside the destination and renames over it
(`build.md`). Closing and flushing panic through `errors.PanicClose(f)` and
`errors.PanicFlush(w)`, and a test touches a file with
`errors.PanicClose(system.Create(path))`.

## JSON

`pkg/notation` has `Marshal` and `MarshalIndent`. Data from our own systems -
database columns, our own daemons' answers - decodes with `MustDecode(s, &v,
verbose)` or `MustDecodeBytes(b, &v, verbose)`, which panic on a bad value.
Input whose failure changes what happens next, such as a try-parse or outside
input being validated, uses `Decode` or `DecodeBytes`, which return the error.

## Time

`pkg/time`'s `Parse` returns a `time.Time` and panics on a bad value; import
`github.com/funtimecoding/soil/pkg/time` in place of the stdlib package when
the stdlib one isn't otherwise needed. For display, `time.FormatCompact(t)`
shows the clock alone for today and the date and minute otherwise. A dashboard
table cell uses `layout.TimeCell(t)`, and a date-only cell takes
`constant.LayoutTimeCellClass`.

## Web, MCP and processes

| Instead of | Use |
|------------|-----|
| setting the JSON header and encoding by hand | `web.EncodeNotation(w, v)` |
| the same, with a status between | `web.ObjectHeader`, `web.Encode` |
| a formatted `"GET /x"` mux pattern | `route.Get(path...)`, `route.Post(...)` |
| `mcp.NewToolResult*` | `response.Fail`, `Success`, `SuccessAny` |
| `exec.Command(name, args...)` | `run.New().Start(name, args...)` |

## When not to wrap

The raw call stays where the caller needs the error to decide what happens: an
existence check with `os.Stat` and `os.IsNotExist`, a directory that may not
exist yet, a try-parse with `json.Unmarshal`. A file remove in a batch, where
the next run cleans up, is reported through the reporter's `CaptureException`
rather than panicked (`error-handling/infrastructure.md`). Generated code is
left as generated.
