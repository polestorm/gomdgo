# Changelog

Versions follow semantic versioning. In 0.x the API may grow; an incompatible change needs a decision record in
`docs/adr/`. Release tags are signed from v0.2.0 on; v0.1.0 and v0.1.1 were tagged before the family started
signing tags (2026-11-26) and are not signed again, because released tags are never moved
(`docs/adr/0017-version-0.1.1-and-immutable-tags.md`).

## v0.2.2 (2026-12-25)

Fixes from a code review of 2026-12-24 and a fix to extended autolinks. The library code of `7762d50` ran
24 core-hours for each of the two fuzzers without a failure (criterion K5, [test log](test-log.md)).

### Fixed

- Footnotes: a reference from the text of a footnote written later (for example `[^y]: see [^x]` after the
  footnote `x`) now gets its back-link too; before, the footnote listed only the references counted up to the
  moment it was written, and the anchor `fnref:1:2` had no link back to it.
- With the default `RawHTMLEscape`, an HTML block shown as text in a tight list item is followed by a line
  break when another block follows it in the item: `- <!-- c -->\n  d` gave `&lt;!-- c --&gt;d`.
- Link labels collapse only spaces, tabs and line endings, as CommonMark says, not other Unicode white space:
  a label with a no-break space no longer matches the same label with a plain space.
- A tab, line feed or carriage return inside a link scheme is skipped when the scheme is checked, as browsers
  skip it: `<java\tscript:…>` is refused like `javascript:`. Before, it was kept as a relative address and was
  safe only because the tab is written as `%09`.

- Extended autolinks (`www.`, `https://`, `http://`, `ftp://`) are recognised before emphasis, so `_` and `*` in
  the path belong to the address, as the GFM specification says: `https://github.com/a/b/blob/main/pkg/__init__.py`
  is one link instead of a link to `…/pkg/` and a bold `init` (`docs/adr/0022-autolinks-before-emphasis.md`).
  Trailing `_` and `*` are still not part of the address, so `_www.example.com_` stays an emphasised link. Email
  addresses are recognised after emphasis as before.
- `gomdgo -o -` writes to standard output instead of a file named `-`; `gomdgo-full` writes a code block as
  plain escaped code when highlighting gives no result.

### Changed

- `Node.Text` documents that a footnote and a footnote reference give the label as it is matched (case folded,
  `[^Note]` gives `note`); the behaviour is unchanged.

## v0.2.1 (2026-12-21)

Three fixes found by a new differential fuzzer that compares the output of gomdgo with goldmark
(`FuzzDifferential` in `tools/compare`; every difference that is not a bug is listed in
`docs/differences.md`). The API does not change.

Tagged after 24 core-hours of fuzzing for each of `FuzzRender` and `FuzzLookaheadMemo` on the library code of
the release, `f36424e`, without a failure (criterion K5, `docs/adr/0012-fuzzing-on-release-candidate.md`;
[test-log.md](test-log.md)). The tag is signed.

### Fixed

- An extended www autolink needs a valid domain with a period after `www.`, as the GFM specification says:
  `www.example` is no longer a link; `www.example.com` still is.
- With `Config.SingleTilde`, tildes follow the "multiple of 3" rule of emphasis, as the reference parser does,
  which this option exists to match: `~~a~b` stays text instead of `~<del>a</del>b`. Without the option only
  runs of two tildes are delimiters and nothing changes.
- A line of only spaces inside a fenced code block in a list item loses the indentation of the item, like any
  other line of the block: in an item indented by two columns, a line of four spaces keeps two, not four.

## v0.2.0 (2026-12-17)

Formulas, case-insensitive code block languages, fixes to code spans and tables, and Go 1.26. The API only
grows: code written for v0.1.1 builds and gives the same output, except for the fixes below.

Tagged after 24 core-hours of fuzzing for each of `FuzzRender` and `FuzzLookaheadMemo` on the library code of
the release, `8bf5046`, without a failure (criterion K5, `docs/adr/0012-fuzzing-on-release-candidate.md`;
[test-log.md](test-log.md)). The tag is signed.

### Added

- Formulas through the new `Config.Math` (`docs/adr/0019-math.md`): `$…$` in a line, `$$…$$` displayed, and a
  fenced block with the language `math`. The text of a formula goes to the caller's `MathFunc` as a `Math` value
  (source, display flag, line and column), and its result is put into the document as it is; gomdgo does not
  render formulas itself. Without `Config.Math` a dollar is an ordinary character, as before. A formula is
  `KindMath` in `Document.Walk`, with its text from `Node.Text` and the new `Node.Display`; a failing
  `MathFunc` stops rendering with an `*Error` of code `ErrMath` (`math-renderer-failed`) whose `Detail` holds
  the start of the formula (up to 60 bytes).
- `cmd/gomdgo-full`, a separate module that replaces `cmd/gomdgo-mermaid`: diagrams through gomermaidgo,
  syntax highlighting through gohighlightgo and formulas through gomathgo v0.1.0, each removable with the tag
  `nomermaid`, `nohighlight` or `nomath` (`docs/adr/0020-full-command.md`). With all three tags it is the
  plain `cmd/gomdgo`.

### Changed

- The language of a code block is matched to the keys of `Config.CodeBlocks` without regard to case, so
  ```` ```Go ```` reaches the function registered under `go`. The function and the `language-` class still get
  the language as written (`docs/adr/0018-code-block-language-case.md`).
- Go 1.26 is the minimum version (`docs/adr/0021-go-1.26.md`). v0.1.1 stays available for Go 1.22.

### Fixed

- A code span after an unmatched run of backticks could be left as text when an earlier code span contained
  a backtick: `` ```a ``b`c`` `d` `` gave `` `d` `` instead of `<code>d</code>`. Found by fuzzing in a
  consumer that uses gomdgo as an oracle. The new test `TestLookaheadMemo` checks every short text from
  several alphabets, comparing the memoised search for the end of a code span or a formula with a search
  without memory; the new fuzzer `FuzzLookaheadMemo` does the same for any text.
- A table row that ended with a backslash and no closing `|` lost its last cell (`x | y\` gave an empty cell),
  and such a header row did not start a table. The backslash now stays in the cell, as in goldmark. Also
  found by fuzzing in the same consumer.

## v0.1.1 (2026-11-25)

The same library code as v0.1.0 on GitHub, with the documentation of the public API in English. Use this
version instead of v0.1.0: the v0.1.0 tag was moved once on the day it was made, so two different contents
exist under that name (`docs/adr/0017-version-0.1.1-and-immutable-tags.md`). Requires Go 1.22.

## v0.1.0 (2026-11-24)

The first version: CommonMark 0.31.2 (652 of 652 examples) and the GFM extensions (24 of 24 examples), safe
output by default, extension points for code blocks and references, alerts and footnotes, `Document.Walk`, and
the command `cmd/gomdgo`. Do not use it; see v0.1.1.
