# Salt State Parser

`pkg/salt` reads a salt state tree without running salt. It answers which
states reach which, under which Jinja condition each include, requisite and
file reference sits, which top.sls entries can match which minions, and,
given facts, which edges fire for which minion. Nothing is rendered: only
conditions and the values they read are evaluated. What one minion really
gets stays salt's answer (test=True, `state.show_sls`); rebuilding salt's
render context in Go is out of scope.

## Pipeline

| Stage | Package | In → out |
|---|---|---|
| Lexer | `pkg/salt/jinja_lexer` | file text → tokens (`pkg/salt/types/token`) |
| Parser | `pkg/salt/jinja_parser` | tokens → template tree (`pkg/salt/types/node`, `pkg/salt/types/expression`) |
| Outline | `pkg/salt/markup_outline` | tree → outline (`pkg/salt/types/outline`): YAML entries nested by indentation, and the Jinja tags, each with its guards (`pkg/salt/types/guard`) |
| State reader | `pkg/salt/state_reader` | outline → edges (`pkg/salt/types/edge`) |
| Top reader | `pkg/salt/top_reader` | top.sls outline → top entries (`pkg/salt/types/top_entry`) |
| Tree | `pkg/salt/state_tree` | every state's edges, top entries, pillar roots, facts → `pkg/salt/types/analysis` |
| Top matching | `pkg/salt/target_match` | match kind, target, minion → truth |
| Expressions | `pkg/salt/guard_evaluator` | expression, minion facts → value (`pkg/salt/types/value`) |
| Templates | `pkg/salt/template_evaluator` | template, minion → evaluation (`pkg/salt/types/evaluation`) |
| CLI | `pkg/tool/gosalt` | `orphans`, `why`, `trace`, `compare`, `owned` |

Token, node, expression and edge kinds are enums in `pkg/salt/constant`.
Node and expression are one tagged type each (kind, children or operands,
name or literal, position), not an interface per kind: the one-type rule
(`package-design.md`) would otherwise turn Jinja's node kinds into dozens of
packages.

## Jinja

The parser covers the slice of Jinja that salt states use, following Jinja2
3.1's `parser.py` function for function. Its tree mirrors Jinja2's node
kinds, so it can be compared with Jinja2's own parse tree field for field.

| Supported | Notes |
|---|---|
| Text, `{{ }}`, `{# #}` | text between tags equals Jinja2's `TemplateData` |
| Whitespace control `-`, `+` | `}}` inside a dict literal does not close the tag |
| `if` / `elif` / `else` | |
| `for` | tuple targets, implicit tuples, inline `if`, `else` |
| `set` (inline), `do` | |
| `macro` | with defaults |
| `include`, `import`, `from` | `ignore missing`; context default on for `include`, off for imports |
| salt's `import_yaml`, `import_json`, `import_text` | one `SaltImport` node (salt desugars it into four) |
| Optional colon after a block header | `{% if a: %}` is valid Jinja2 |

Not supported, failing with "tag ... not supported" instead of a guess:
`raw`, `call`, `filter`, `with`, `block`/`extends`, block `set`,
`break`/`continue`, recursive loops, salt's `load_*` blocks.

The environment is salt's default: the trailing line break is dropped
(`keep_trailing_newline` off), no `trim_blocks` or `lstrip_blocks`. A master
that sets `jinja_trim_blocks` or `jinja_lstrip_blocks` renders differently
from what the reader assumes.

Syntax errors are positioned `validation` errors: the parser panics inside
and recovers at its entry. A file that does not parse renders nothing: it is
reported under `unparsed` with the parser's error and passes no edges on
(see Incomplete analysis).

## YAML under Jinja

State YAML is only well-formed after rendering, so it never goes to a YAML
parser. `markup_outline` builds its structure from the template tree once,
for both readers:

- Lines are assembled from the tree; each `{{ }}` becomes `{{}}`, so a
  templated name stays a pattern.
- A line belongs to the guards at its first non-blank character, since
  whitespace control can move a line break across a tag. A line of Jinja
  tags alone disappears.
- Entries nest by indentation into a tree; a list item at its key's own
  indentation belongs to that key, as YAML allows.
- Comments are stripped outside quotes; block scalars (`|`, `>`) are
  skipped.
- Every Jinja statement and `{{ }}` is kept beside the entries with its
  guards, so a reader sees `include`, `import` and the string literals
  inside tags without walking the template again.
- A guard is one condition (branch, loop or macro) together with the
  earlier branches' tests that must be false.

The state reader reads `include:` items (absolute, relative `.name`,
templated), state IDs, functions, `name` and `names`, requisites
(`module: name`, `sls: name`, bare IDs, `_in`, `_any`), the `- sls:` list
of orchestrate states, `salt://` references in values and in string
literals inside tags, and template references. A state file takes any
argument a state module does, so the state reader passes over keys it does
not know.

Requisite targets are matched the way salt's `check_requisite` does:
fnmatch on the ID or on a `name`/`names` value, module-aware; a bare target
or `id:` matches any module. Templated targets are skipped; templated IDs
and names match as patterns. A target no state satisfies is a dangling
requisite.

## Top file

salt renders top.sls per minion with Jinja and YAML, like a state file, so
it goes through the same lexer, parser and outline. Unlike a state file its
grammar is closed, and the top reader follows salt's `top_matches` for all
of it:

| Form | Read as |
|---|---|
| `<environment>:` with targets | the environment of the entries below it |
| `'<target>':` with a list | one entry per state item |
| `'<target>': <state>` | one entry |
| `- <state>` | an entry in the target's environment |
| `- <environment>: <state>` | an entry in that environment; live only if that environment is |
| `- match: <kind>` | the matcher of every entry of its target, wherever it sits in the list |

Anything else (`subfilter`, a bare `-`, a scalar where a list belongs, a
list where a mapping belongs) is a positioned read failure of top.sls and
counts as unparsed. Each entry carries the guards of its item, a single
state target those of its target line.

## Top matching

Without `- match:` a target is compound, salt's `confirm_top` default.
With facts, an entry holds for a minion when its target matches and its
guards hold in that minion's render of the top file; a top render that
fails gives the minion no entry at all, as in salt. Each matcher follows
salt's own, from its matcher modules and the `subdict_match` and
`traverse_dict_and_list` helpers in its data utilities:

| Matcher | Behaviour |
|---|---|
| `glob` | Python's fnmatch, case-sensitive; `[!...]` negates, a leading `^` in a class is literal |
| `pcre` | start-anchored; a leading `(?!...)` is evaluated as "the rest matches and this does not" |
| `list` | exact ids, comma separated |
| `grain`, `grain_pcre` | lowercased; the deepest key first; list members, list indexes (negative too) and embedded dicts along the path; a dict value matches by key or deeper |
| `compound` | split on whitespace only, so `(web*` is a glob; `and` implied before `not`; engines `G P L E`, with an optional one-character delimiter (`G%@os%Debian`); other letters are globs |

Truth is three-valued, and unknown counts as possible everywhere: a pattern
Go's regexp cannot compile, a grain the snapshot did not collect, and the
engines `I J N S R` are unknown. A compound target salt's `eval` would reject
(`not not`, adjacent operands, a leading operator, unbalanced parentheses)
matches nothing, as in salt.

Minions come from facts snapshots, one JSON file per master:

```json
{
  "master": "<name>",
  "taken": "<RFC 3339 time the facts left the master>",
  "collected": ["os", "oscodename", "roles"],
  "grains": {"<minion id>": {"os": "Debian"}},
  "pillar_collected": ["<key>"],
  "pillar": {"<minion id>": {"<key>": "<value>"}}
}
```

`collected` and `pillar_collected` name the grains and pillar keys the
snapshot holds; a key outside them is unknown, not absent, and so is every
pillar key of a minion missing from `pillar`. A minion is known by its
master and its id together, since the same id can be accepted on two
masters with different grains. With `gosalt orphans --facts`, a live entry
that holds for no minion is an `idle_entries` entry. Without facts every
entry counts, whatever its guards.

## Guard evaluation

For one minion, `pkg/salt/template_evaluator` walks a file's template
and answers each edge: fires, never, fails or unknown
(`pkg/salt/types/evaluation`, `Fires(edge)`). Expressions are evaluated
by `pkg/salt/guard_evaluator` against the minion's facts, the way salt
renders them: Jinja2 under `StrictUndefined`.

| Value | Meaning |
|---|---|
| known | string, number, boolean, none, list or dictionary |
| undefined | a collected fact the minion lacks; using it fails, except `is defined`, `\| default` and `.get` |
| failed | the render stops here |
| unknown | a fact not collected, a runtime call (`salt['cmd.run']`), an unset name, a type mix Python 2 and 3 answer differently |

- `set` is followed in template order. An `if` passes its variables on;
  a variable set in a branch that may or may not run becomes unknown
  unless every possible branch leaves the same value. A `for` and a
  macro keep their variables; the outer value survives the loop.
- A call to a changing method (`append`, `update` and the like) makes
  its variable unknown, also after the loop it ran in.
- A failure where the code is surely reached makes the whole file fail
  for that minion; under an uncertain branch the file may fail, and
  every edge in it becomes unknown.
- A fact the snapshot does not hold counts as present with an unknown
  value, never as missing: "fails" comes only from collected facts.
- The names salt dispatches on (filters, tests, methods, salt
  functions) are lookup tables in `pkg/salt/constant`; anything outside
  them is unknown.

With facts, `state_tree` walks each minion from the top entries that
hold for it (or may), evaluates every state it reaches once, and follows
a link (an include, an `sls` requisite, a Jinja include of a `.sls`)
only when it fires or is unknown; a templated link reaches every state
its pattern matches, and a file that surely fails or does not parse
passes nothing on. The walk runs to a fixed point, so include cycles
end. A state the walk may reach (an unknown entry, an unknown link)
counts as rendered for that minion: a change is only proven to leave a
minion alone when every render it might get stays the same, and counting
"maybe" as "no" would let a change to an uncertain render pass as clean.
The walk's result per minion (`state_tree.coverage`,
`pkg/salt/types/render_coverage`) holds each minion's states, how many
minions render each state, the guarded edges that fire for at least one
of them, and the minions on which each state surely fails. Over all
minions `gosalt orphans --facts` reports:

| Report | Meaning |
|---|---|
| `never_fires` | a guarded edge (state, include, requisite, file, template) that fires for no minion rendering its state, unless another edge of the same state, kind and target does |
| `fails` | a state and the minions on which it surely fails to render |
| `unrendered` | a reached or possible state no minion renders: reached only through idle top entries, links that never fire, or files that fail |

## Per-minion evidence

`gosalt compare --facts` walks the tree before and after a change for
every minion of the snapshots:

| Field | Meaning |
|---|---|
| `facts` | each snapshot's master and the time it was taken; with facts, `clean` rests on these, and an old snapshot reads as one |
| `render_lost`, `render_gained` | a state and the minions whose render loses or gains it |
| `new_fails` | a state and the minions on which it newly fails to render |

With facts, `clean` means no render changes, no new failure, and none
of the static findings (new missing or unreached states, unreached
files, dangling states, files or requisites, unparsed files). Lost
reach is reported but does not decide: removing a state no minion
renders, or an idle top entry with the states only it reaches, loses
reach on paper and changes no minion. A new unreached state still
counts, so a removal takes its orphans with it. Without facts `clean`
also asks that no state loses reach.

`gosalt why --facts` adds how many minions render the state and, per
chain, what keeps it from them:

| Field | Meaning |
|---|---|
| `idle` | the chain's live top entry holds for no minion |
| `never_fires` | links on the chain that fire for no minion rendering the state they sit in, unless another link of that state to the same target fires |
| `fails` | states on the chain, before its end, that surely fail for every minion rendering them, so they pass nothing on |

A state that fails on some of its minions is not in `fails`: it still
passes its includes on for the others, so it does not explain why a
state after it renders nowhere. That cause shows in `orphans --facts`
under `fails`.

## Incomplete analysis

There is one reader per file, as in salt, and no fallback that guesses at
a file the parser refuses. While top.sls or any reached or possible state
does not parse, no command that answers from reach (`orphans`, `compare`,
`why`, `trace`, `owned`) gives a report: it exits non-zero with
`incomplete_analysis.IncompleteAnalysisError`, naming each such file with
its parser error. Otherwise a state only that file includes would show as
unreached, and `compare` would call its deletion clean. `compare` names
the tree (before or after the change) the files are in. The pillar roots
count the same way, since the files their live pillar states name count
as used: their blocking files are named `pillar:<name>`. A file that does
not parse and that nothing reaches is listed under `unparsed` and blocks
nothing; `compare` counts a newly unparsed file as unclean. A file salt
renders and the parser refuses marks a missing parser feature: it gets a
fixture first, then the parser learns it.

## Testing

- **Fixtures** in `fixture/salt/`: `jinja/` (one file per lexer, parser,
  reader or top reader case), `requisite/` and `target/` (small trees with
  a top.sls), `top_condition/` and `top_forms/` (top files with guards and
  every item form), `unparsed/`, `unparsed_top/`, `unparsed_possible/`
  and `top_subfilter/` (trees the analysis refuses), `minion_facts/`
  (snapshots, one minion id on two masters), `evaluator/` (expressions,
  assignments and template files), `evaluation/` (a tree for the
  per-minion reports and the `compare --facts` changes), `why_steps/`
  (twin links, a chain through a state no minion renders, a state
  failing on some minions). Names are neutral (`alpha`, `host.example`).
- **Real salt first.** Every expectation is checked against real Jinja2 and
  salt before it goes into a test, in salt's container images
  (`ghcr.io/saltstack/salt-ci-containers/salt`): the Jinja2 parse tree
  through salt's environment, salt's matchers called with the fixture's
  grains, salt's `HighState.top_matches` for the fixture's minions, and
  per minion the states salt's `render_state` renders and fails, before
  and after each change a `compare` test makes. A grain the snapshot does
  not collect is unknown to the parser; the lab renders once per value
  it can take and joins the answers.
- **Testers** in `pkg/salt/unit/` and `pkg/tool/gosalt/unit/`:
  `jinja_tester` (tokens, texts, positions, outlines, edges, top entries,
  failures),
  `target_tester` (matched and unknown minions), `evaluator_tester`
  (expression values, edge answers per minion), `command_tester` (runs
  gosalt). Expected values stay literal; inputs may use constants.
- **Breaks.** Each change is proven by breaking the code it guards with
  `gobreak`; a surviving break means a missing case or dead code.
- **Real trees.** Parity runs on real repositories (Jinja2's tree for every
  file, salt's `--preview-target` for every top target, salt's
  `top_matches` for every minion, salt's own render of every file for
  every grain combination its minions have, every minion's rendered
  states before and after a real removal) read private trees, so they
  run in the consuming repository, not in soil.
