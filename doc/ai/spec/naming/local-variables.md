# Local Variables

`gofix` names locals by the letters of their type - `e`, `f`, `g` for errors,
`x` for a context, `z` for a gzip writer - and steps through the word's
letters when one is taken. Take its answer.

A local that would shadow an imported package takes a letter, and the package
keeps its name.

When letters run out, use a short `<verb>Fail` such as `saveFail`. Needing a
descriptive error name usually means the function wants splitting, and better
still is no variable at all: `errors.PanicOnError(call())`.

On `*Server` methods the receiver is `s` and the `*http.Request` is `q`.

A function literal's parameter of a struct type takes its letter the same way,
since no caller reads a closure's signature: a cobra `Run` names its
`*cobra.Command` `c`, or `o` when an outer `c` is captured, then `m`.
