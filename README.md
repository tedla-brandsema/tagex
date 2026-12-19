# Tagex

*Tagex* is an extensible library for processing custom struct tags.

[![Go.Dev reference](https://img.shields.io/badge/go.dev-reference-007d9c?logo=go&logoColor=white&style=flat-square)](https://pkg.go.dev/github.com/tedla-brandsema/tagex)
![Tests](https://github.com/tedla-brandsema/tagex/actions/workflows/test.yml/badge.svg)
[![Go Report Card](https://goreportcard.com/badge/github.com/tedla-brandsema/tagex)](https://goreportcard.com/report/github.com/tedla-brandsema/tagex)
[![License:MIT](https://img.shields.io/badge/License-MIT-brightgreen.svg)](https://opensource.org/licenses/MIT)

## What Tagex is

Struct tags are just metadata strings — Go gives you the tag, but acting on it
means writing reflection by hand for every field, type, and parameter. Tagex
fills that gap. You implement a typed *directive* once, register it against a tag
key, and Tagex walks your struct (including nested/embedded structs and slices,
arrays, and maps of structs) to apply it:

- **Directives are typed** — `Handle(val int)` only ever sees `int` fields; a
  mismatch is a typed error, not a panic.
- **Parameters are declared, not parsed** — tag a directive's own fields with
  `param` and Tagex fills them, with `required`/`default` semantics and pluggable
  conversion. Single-quote a value to embed `,`, `;`, or `=` (`pattern='\d{1,3}'`).
- **Two modes** — `EvalMode` validates a field; `MutMode` writes a transformed
  value back.
- **Chained directives** — apply several to one field with `;`
  (`val:"trim;length, min=3"`); they run left to right, each `MutMode` result
  feeding the next.
- **Lifecycle hooks** — run `Before`, `Success`, and `Failure` callbacks around
  processing.
- **Structured errors** — failures carry the stage, field path, directive, and
  parameter so callers can inspect them with `errors.As`.
- **Safe to share** — once its directives are registered, a `Tag` can be reused
  across goroutines; `ProcessStruct` keeps per-call state off the shared directives.

## Installing

Requires **Go 1.22** or later.

```bash
go get github.com/tedla-brandsema/tagex@v0.5.0
```

```go
import "github.com/tedla-brandsema/tagex"
```

## Quick start

Implement `Directive[T]` for the field type, create a tag with
`tagex.NewTag` and register the handler under its name. For example,
after defining the [range directive and Car](examples/validate/main.go),
the caller connects them in three steps.

```go
check := tagex.NewTag("check")
tagex.MustRegisterDirective(check, &RangeDirective{})
err := check.ProcessStruct(&car)
```

Pass several tags to `tagex.ProcessStruct(&car, check, other)` for a single
walk, or use `ProcessStructAll` to collect field errors.

Run `go run ./examples/validate` from the repository root. The same range
directive accepts four doors and rejects five. Follow the [worked example](docs/quick-start.md)
to see how the tag selects the rule and supplies its bounds.

[Overview](docs/index.md) · [Learn](docs/quick-start.md) · [Reference](docs/index.md#reference) · [Cookbook](docs/cookbook.md) · [Architecture](docs/architecture.md)

## Core concepts

- **[Directives](docs/directives.md)** — the `Directive[T]` interface, `EvalMode`
  vs `MutMode`, multiple tags in one pass, and nested structs/collections.
- **[Parameters](docs/parameters.md)** — `param` tags, the `required`/`default`
  matrix, default conversion, and custom conversion via `ParamConverter`.
- **[Lifecycle hooks](docs/hooks.md)** — `Before`, `Success`, and `Failure`.
- **[Errors](docs/errors.md)** — the typed error model and how to inspect it.

## Examples

Runnable programs in [examples/](examples/) — run one with `go run ./examples/<name>`:

- [policy](examples/policy/) — apply different worker limits to the same job type and queue only successful jobs.
- [validate](examples/validate/) — an `EvalMode` directive that checks a field without changing it.
- [mutate](examples/mutate/) — a `MutMode` directive whose result is written back to the field.
- [chained](examples/chained/) — several directives on one field with `;`, run left to right.
- [custom-converter](examples/custom-converter/) — a directive implementing `ParamConverter` for a `[]int` parameter.

## Documentation

Full documentation is in [docs/](docs/index.md). Package reference and Go testable
examples render on [pkg.go.dev](https://pkg.go.dev/github.com/tedla-brandsema/tagex).

## Status

Tagex is **pre-1.0 (0.x)**: the API is still settling, and breaking changes bump
the minor version. See the [changelog](CHANGELOG.md) for what changed and the
full stability policy, and pin a version.

## License

Tagex is licensed under the terms in [LICENSE](LICENSE).
