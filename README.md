# bg2md-go

A Go port of [bg2md.rb](https://github.com/jgclark/BibleGateway-to-Markdown): fetch a
Bible passage from BibleGateway.com and print it as Markdown.

## Why Go?

- Single static binary, no runtime to install.
- Trivial cross-compilation to macOS / Linux / Windows (amd64 + arm64).
- Passage HTML is parsed with a real DOM parser (`goquery`) instead of regex soup,
  making it far more robust to BibleGateway markup changes.

## Build

```sh
go mod tidy
make build         # produces ./bg2md
make cross         # cross-compiles into dist/
```

## Usage

```sh
./bg2md -v NIV "John 3:16-18"
./bg2md -v ESV -l "Psalm 23"
./bg2md --list-versions
./bg2md -t testdata/john3.html "ignored"   # parse a saved HTML file
```

Flags mirror the original Ruby script:

| Flag | Meaning |
|------|---------|
| `-b` | Bold the words of Jesus |
| `-c` | Exclude copyright notice |
| `-e` | Exclude editorial headers |
| `-f` | Exclude footnotes |
| `-i` | Verbose |
| `-l` | Start chapters/verses on newlines with H5/H6 |
| `-n` | Exclude verse/chapter numbers |
| `-r` | Exclude cross-references |
| `-t FILE` | Parse HTML from FILE instead of fetching |
| `-v VER` | Bible version (default `NET`) |
| `--list-versions` | Print supported English version codes |
| `--no-clipboard` | Skip copying output to the clipboard |

## Project layout

```
cmd/bg2md/          CLI entry point
internal/fetch/     HTTP client for biblegateway.com
internal/parser/    DOM -> Markdown conversion
internal/versions/  List of supported English version codes
```

## Adding new versions

Append the BibleGateway version code to `internal/versions/versions.go`. That's it —
the fetch and parse layers are version-agnostic.
