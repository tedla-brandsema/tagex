# Tagex overview

Use Tagex to put the choice of operation next to the field it affects.
A field annotation names the operation, the caller supplies the registry
that resolves that name, and a typed Go directive implements it. The root
struct can decide what happens after all selected operations succeed.

## What should happen to the value?

| Goal | Design |
| --- | --- |
| Normalize an imported identifier | [Chain mutations](cookbook.md#normalize-a-name) to trim and uppercase it. |
| Adapt a request to an account plan | [Choose a registry](cookbook.md#limit-a-setting) with the appropriate worker cap. |
| Reject an invalid value | [Evaluate the field](quick-start.md) and return an error. |
| Interpret a domain-specific limit | [Choose a converter](parameters.md#same-type-different-units) for bytes or durations. |
| Enqueue a processed job | [Use the root’s success hook](cookbook.md#act-on-success) once the walk succeeds. |

Validation is one use of `EvalMode`. Tagex ignores the returned value in
that mode. If you need a pure check, keep side effects out of the handler
and avoid modifying data behind pointers, maps or slices.

The [parameter binder](parameters.md#using-parameters-without-directives) and
[hook helpers](hooks.md#using-hooks-without-tag-processing) can also run independently.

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
