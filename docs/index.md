# Tagex overview

A struct tag describes a rule. Your Go code gives the rule its meaning.
Use Tagex when several fields share a behavior but need different parameters.
For a single field with a one-off check, a direct Go call may be simpler.

For example, the same range directive can check a door count or a seat count.
The tag supplies the bounds. Changing the field's bounds leaves the handler alone.

## Learn

Start with [four doors or five](quick-start.md). Then [combine transformations](cookbook.md#normalize-a-name)
and [follow the execution path](architecture.md#execution-order).

## Reference

- [Directives](directives.md) covers registration, types, mutation, chains and nested fields.
- [Parameters](parameters.md) defines quoting, defaults and conversion.
- [Lifecycle hooks](hooks.md) defines callback order and error propagation.
- [Errors](errors.md) explains how to locate a failure and collect several.
- [Go API](https://pkg.go.dev/github.com/tedla-brandsema/tagex@v0.5.0) lists exported signatures.

Reference snippets illustrate individual operations. For complete programs,
see the [examples directory](../examples/).

## Cookbook

[Choose a recipe](cookbook.md) for cleaning input, interpreting parameters,
limiting a setting or deferring work until processing succeeds.

## Architecture

[Follow a call through Tagex](architecture.md) to see which choices belong
to the tag, the directive and the struct being processed.
