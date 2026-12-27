# go-term-markdown

[![Go Reference](https://pkg.go.dev/badge/github.com/MichaelMure/go-term-markdown.svg)](https://pkg.go.dev/github.com/MichaelMure/go-term-markdown)
[![codecov](https://codecov.io/gh/MichaelMure/go-term-markdown/branch/master/graph/badge.svg)](https://codecov.io/gh/MichaelMure/go-term-markdown)
[![GitHub license](https://img.shields.io/github/license/MichaelMure/go-term-markdown.svg)](https://github.com/MichaelMure/go-term-markdown/blob/master/LICENSE)
[![Gitter chat](https://badges.gitter.im/gitterHQ/gitter.png)](https://gitter.im/the-git-bug/Lobby)

`go-term-markdown` is a go package implementing a Markdown renderer for the terminal.

Note: Markdown being originally designed to render as HTML, rendering in a terminal is occasionally challenging and some adaptation had to be made. 

The parsing is done by [goldmark](https://github.com/yuin/goldmark), which makes this renderer fully [CommonMark](https://commonmark.org/) compliant.

Features:
- formatting
- links
- lists
- task lists
- tables
- images
- code blocks with syntax highlighting
- basic HTML support

Additionally, this renderer is packaged as a standalone terminal viewer at https://github.com/MichaelMure/mdr/

## Usage

```go
import (
	"os"

	markdown "github.com/MichaelMure/go-term-markdown"
)

func main() {
	source, err := os.ReadFile("README.md")
	if err != nil {
		panic(err)
	}

	err = markdown.Render(os.Stdout, source, 80, 6)
	if err != nil {
		panic(err)
	}
}
```

## Example

Here is the [README](https://github.com/MichaelMure/go-term-text/blob/v0.2.4/Readme.md) of `go-term-text` rendered with `go-term-markdown`:

![rendering example](misc/result.png)

Here is an example of table rendering:

![table rendering](misc/table.png)

## Origin

This package has been extracted from the [git-bug](https://github.com/MichaelMure/git-bug) project. As such, its aim is to support this project and not to provide an all-in-one solution. Contributions or full-on takeover as welcome though.

## Contribute

PRs accepted.

## License

MIT
