# gofimports

[![Go](https://github.com/haunt98/gofimports/actions/workflows/go.yml/badge.svg)](https://github.com/haunt98/gofimports/actions/workflows/go.yml)
[![gitleaks](https://github.com/haunt98/gofimports/actions/workflows/gitleaks.yml/badge.svg)](https://github.com/haunt98/gofimports/actions/workflows/gitleaks.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/haunt98/gofimports.svg)](https://pkg.go.dev/github.com/haunt98/gofimports)
[![Latest Version](https://img.shields.io/github/v/tag/haunt98/gofimports)](https://github.com/haunt98/gofimports/tags)

Group Go imports with my opinionated preferences.

First is **standard**. Then **third party**, then **company** if exist. The last is **local**.

Also main selling point of this tool is to handle imports only. So please run `gofumpt` or `gofmt` to format you files
after running this tool.

## Install

With Go version `>= 1.16`:

```sh
go install github.com/haunt98/gofimports/cmd/gofimports@latest
```

## Usage

```sh
# Format ./internal with:
# - print impacted file (-l),
# - write to file (-w),
# - print diff (-d)
# - company prefix, split using comma (,)
gofimports -l -w -d --company github.com/make-go-great,github.com/haunt98 ./internal

# Format ./internal with:
# - write
# - stock mode, only split standard and non standard
gofimports -w --stock ./internal

# Read a Go file from stdin and print the formatted source
gofimports < main.go

# Use - explicitly, for example to show a diff
cat main.go | gofimports -d -
```

With no paths, gofimports reads piped input or shows help at an interactive terminal.
Use `-` to read stdin explicitly. The nearest `go.mod` in the working directory or its
parents determines the local import group. Outside a module, grouping still works
without a local group. Use `-l` or `-d` to report changes instead of printing the source.
Stdin cannot be combined with file paths or `-w`.

Example result:

```go
import (
    "fmt"

    "github.com/urfave/cli/v2"
    "github.com/pkg/diff"

    "github.com/make-go-great/color-go"

    "github.com/haunt98/gofimports/internal/imports"
)
```

## Developer

Each time Go release major version, run `go run ./cmd/stdimports` to update `./internal/imports/data/std_packages.txt`.

## Thanks

- [goimports](https://pkg.go.dev/golang.org/x/tools/cmd/goimports)
- [mvdan/gofumpt](https://github.com/mvdan/gofumpt)
- [incu6us/goimports-reviser](https://github.com/incu6us/goimports-reviser)
- [dave/dst](https://github.com/dave/dst)
