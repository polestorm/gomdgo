# Using gomdgo

## Library

```go
import "github.com/polestorm/gomdgo/markdown"

html := markdown.Render(src) // CommonMark + GFM, safe defaults, never fails
```

Settings go into `markdown.Config`; parsing and writing are separate steps, so a validator can inspect the
document in between:

```go
conv := markdown.New(markdown.Config{RawHTML: markdown.RawHTMLOmit, HeadingIDs: true})
doc := conv.Parse(src) // never fails
doc.Walk(func(n markdown.Node, entering bool) bool {
    if entering && n.Kind() == markdown.KindImage {
        line, col := n.Position()
        log.Printf("%d:%d: image %s", line, col, n.Destination())
    }
    return true
})
out, err := doc.HTML() // an error can only come from a caller-supplied extension
```

### What is on by default

- **CommonMark 0.31.2**, complete.
- **GFM extensions**: tables, strikethrough (`~~text~~`), task lists, extended autolinks and the tag filter.
  `Config.Disable` turns them off one by one; `markdown.GFM` turns all of them off for plain CommonMark.
- **Safe output**: raw HTML from the source is written as text, and link destinations must use an allowed scheme
  (`http`, `https`, `mailto`, `tel`). Invalid UTF-8 and U+0000 become U+FFFD before parsing.

### Options

| Field of `Config` | Effect |
|---|---|
| `RawHTML` | `RawHTMLEscape` (default), `RawHTMLOmit` or `RawHTMLPass` |
| `Schemes`, `AnyScheme` | the allow-list of link schemes, or no check at all |
| `Disable` | GFM extensions to turn off |
| `Enable` | opt-in extras: `Alerts` (`> [!NOTE]`) and `Footnotes` |
| `HeadingIDs` | `id` attributes on headings |
| `SingleTilde` | `~text~` is struck through as well |
| `TableAlignStyle` | table alignment as a `style` attribute instead of `align` |
| `CodeBlocks` | a function per code block language, see below |
| `References` | a function that resolves `[[target]]` references, see below |

### Extension points

Instead of raw HTML, the caller plugs in functions. A fenced code block with a registered language is rendered by
the caller's function; `[[target]]` references are resolved by the caller's function.

```go
conv := markdown.New(markdown.Config{
    CodeBlocks: map[string]markdown.CodeBlockFunc{
        "mermaid": func(b markdown.CodeBlock) ([]byte, error) { return renderDiagram(b.Code) },
    },
    References: func(r markdown.Reference) (markdown.ReferenceLink, error) {
        return markdown.ReferenceLink{Href: "/records/" + r.Target}, nil
    },
})
out, err := conv.Render(src)
```

When such a function fails, `err` is a `*markdown.Error` with a stable `Code` (`code-block-renderer-failed`,
`reference-resolver-failed`, `math-renderer-failed`), the `Line` and `Column` of the block, reference or formula
in the source, and the original error. No partial output is returned.

### Formulas

`Config.Math` turns on formulas and renders them. gomdgo only finds them; what the notation means is up to the
function. With [gomathgo](https://github.com/polestorm/gomathgo) (a subset of LaTeX to MathML):

```go
conv := markdown.New(markdown.Config{
    Math: func(m markdown.Math) ([]byte, error) {
        return formula.MathML(m.Source, formula.Options{Display: m.Display})
    },
})
```

| Source | `Math.Display` |
|---|---|
| `$E = mc^2$` inside a line | `false` |
| `$$\frac{a}{b}$$` inside a paragraph | `true` |
| a fenced code block in the language `math` | `true` |

- The text of a formula is not Markdown: `_`, `*`, backslashes and `<` reach the function as they stand.
- An opening `$` must not be followed by white space; a closing `$` must not be preceded by white space or
  followed by a digit. So `$5 and $10` stays text. Write `\$` for a dollar sign wherever there is doubt.
- A formula of several lines is safest as a `math` block: `$$…$$` lives inside a paragraph, so an empty line
  ends it and a line starting with `- ` or `# ` is read as a list or a heading.
- In a table cell `|` separates cells also inside a formula; write `\Vert` or `\mid` there.
- Without `Config.Math` the dollar sign is an ordinary character and a `math` block is an ordinary code block.
- To show the source instead of failing the whole document when a formula cannot be rendered, return an escaped
  fallback from the function instead of an error.

### What it deliberately does not do

Definition lists, typographic replacements, attribute syntax (`{#id .class}`), typesetting of formulas (see
[Formulas](#formulas)), hard line breaks as an
option, XHTML output, caller-defined syntax, and modification of the document tree.

## Command line

```sh
go install github.com/polestorm/gomdgo/cmd/gomdgo@latest

gomdgo README.md > README.html           # a fragment, safe defaults
gomdgo -standalone -title "Read me" -heading-ids -o README.html README.md
cat notes.md | gomdgo -alerts -footnotes
```

The flags mirror `Config`: `-raw-html escape|omit|pass`, `-schemes`, `-any-scheme`, `-commonmark`, `-alerts`,
`-footnotes`, `-heading-ids`, `-single-tilde`, `-table-align-style`. `-standalone` writes a complete HTML
document. The command does not run other programs; a `mermaid` code block comes out as an ordinary code block.
Exit codes: 0 success, 1 read, write or rendering error, 2 wrong arguments.

### With diagrams, highlighting and formulas: `gomdgo-full`

The same command with three additions, all of them on by default:

| Addition | Library | What it does | Build tag that removes it |
|---|---|---|---|
| diagrams | [gomermaidgo](https://github.com/polestorm/gomermaidgo) | a `mermaid` code block becomes inline SVG | `nomermaid` |
| syntax highlighting | [gohighlightgo](https://github.com/polestorm/gohighlightgo) | code blocks in the languages it knows get coloured | `nohighlight` |
| formulas | [gomathgo](https://github.com/polestorm/gomathgo) | `$…$`, `$$…$$` and a `math` block become MathML | `nomath` |

It lives in its own module inside this repository, so the library itself stays free of dependencies. Build it
from a clone:

```sh
cd cmd/gomdgo-full
go build -trimpath -ldflags="-s -w" .                         # all three, about 6.9 MB on macOS arm64
go build -trimpath -ldflags="-s -w" -tags "nohighlight nomath" .  # diagrams only, about 6.3 MB
./gomdgo-full -standalone -o doc.html doc.md
```

A removed addition is not in the binary at all; with all three tags the command is the same as `gomdgo`. The
additions run in the same process, through `Config.CodeBlocks` and `Config.Math`, so raw HTML in the document
is still escaped. With `-standalone` the stylesheets of the diagrams and of the highlighting theme (light or dark
with the system, light on paper) go into `<head>`. A diagram or a formula that cannot be rendered stops the
command with exit code 1 and its line in the document. Go has no optional dependencies, which is why this is a
second command and not a build tag of `gomdgo`
([adr/0015-combined-binary.md](adr/0015-combined-binary.md), [adr/0020-full-command.md](adr/0020-full-command.md),
in Polish). To wire in another renderer, write a `main.go` of your own against the library, as in the extension
point example above.
