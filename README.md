# Tagex

Tagex is a Go library for applying your own operations to struct fields.
Write the behavior once, select it with a struct tag and reuse it across
types without writing your own reflection code.

[![Go.Dev reference](https://img.shields.io/badge/go.dev-reference-007d9c?logo=go&logoColor=white&style=flat-square)](https://pkg.go.dev/github.com/tedla-brandsema/tagex)
![Tests](https://github.com/tedla-brandsema/tagex/actions/workflows/test.yml/badge.svg)
[![Go Report Card](https://goreportcard.com/badge/github.com/tedla-brandsema/tagex)](https://goreportcard.com/report/github.com/tedla-brandsema/tagex)
[![License:MIT](https://img.shields.io/badge/License-MIT-brightgreen.svg)](https://opensource.org/licenses/MIT)

## Introduction

When several parts of an application accept the same data, each one
needs to apply the same rules. Copying checks and transformations into
every import path makes it easy for those paths to disagree.

With Tagex, you declare which operation a field needs beside the field
itself. You implement that operation as a **directive**, a Go type
with a method that accepts the field value.
Tagex finds the fields, converts the tag arguments and calls the
directives when your application asks it to process the struct.

A directive can inspect a value or write a replacement. You can run
several in sequence, choose a different implementation for a particular
call and collect errors across nested structs and collections. Hooks on
the root let you act on the outcome of the whole call.

### Prerequisites

Use [Go 1.22 or newer](https://go.dev/dl/). Run `go version` to check.
Tagex is a library. You add it to a Go module.

## Installing

In an existing module, run this command from the folder containing `go.mod`.

```sh
go get github.com/tedla-brandsema/tagex@v0.5.0
```

Starting without a project? The [Quickstart](docs/quick-start.md)
explains how to create a module and run a complete program.

## Quickstart

This example tags a door count for review if it falls outside the range
from two through four.

```go
type Car struct {
	Doors int `check:"range, min=2, max=4"`
}
```

The application defines what `range` means. In the
[complete program](https://raw.githubusercontent.com/tedla-brandsema/tagex/29cd98d808f1a81192c01172a857e267a06bda48/examples/validate/main.go), the directive compares
the door count with the two bounds. The caller registers it under
`check` and passes a pointer to each car.

If you have a checkout, run `go run ./examples/validate` from the
repository root. The first listing passes. The second reports that
five is outside the configured range. The original count stays intact.

## Documentation

- [Overview](docs/index.md) explains when to use Tagex.
- [Quickstart](docs/quick-start.md) walks through the range check.
- [Architecture](docs/architecture.md) shows how the registry, handler and root interact.
- [Cookbook](docs/cookbook.md) gives runnable recipes for transformations, policies and error reporting.
- [API reference](docs/reference.md) covers the processing functions and their contracts.

## Core concepts

- [Directives](docs/directives.md) explains registration, types, chaining and nested fields.
- [Errors](docs/errors.md) shows how to identify a failure without parsing messages.
- [Lifecycle hooks](docs/hooks.md) covers `Before`, `Success` and `Failure`.
- [Parameters](docs/parameters.md) covers defaults, quoting and custom conversion.

## Examples

The [examples directory](examples/README.md) lists programs you can run
from a checkout. For exported signatures and Go examples, see
[pkg.go.dev](https://pkg.go.dev/github.com/tedla-brandsema/tagex@v0.5.0).

## Status

Tagex is **pre-1.0 (0.x)**. Breaking changes bump the minor version. See the [changelog](CHANGELOG.md) for what changed and the
full stability policy, and pin a version.

## License

Tagex is licensed under the terms in [LICENSE](LICENSE).
