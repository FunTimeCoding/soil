# Pairs

Two things named for their positions - before and after, from and to, inside
and outside - take the words their domain already has for the two ends.

- **A change** has an `Old` and a `New` state (`FieldChange{Old, New}`); a
  parameter or local keeps the bare `before` and `after`.
- **A move or a diff** runs from `Source` to `Target` (`gosource diff --source
  --target`).
- **A tree compared at two points**, where `New…` already means introduced,
  holds a `Base` and a `Head`, git's words: salt's
  `go:pkg/salt/types/compare_report.Report`, `gosalt compare --base`.
- **Around a position** are `Preceding` and `Following`, the messages around a
  tool call (`go:pkg/generative/types/tool_context_result.Result`).
- **A message** has a `Sender` and a `Recipient`, and the commit a push leaves
  is its `Revision`.
- **Inside and outside** a package or a module are own and foreign
  (`OwnPackage`, `RefuseForeign`); leaving a scope is an escape
  (`ConcernScopeEscape`).
- **A state** is enabled or disabled (`CruiseEnabled`), an HTML checkbox's
  `"on"` is checked (`ToggleChecked`), and a split function's end-of-data flag
  is `final`.
