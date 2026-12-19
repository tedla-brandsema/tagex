# Tagex overview

Tagex lets Go developers define an operation once and use struct tags
to apply it to many fields. You write the code that checks or transforms
a value. Tagex finds the fields and calls your code with the right Go type.

## Introduction

A struct definition tells you what a field can hold. It rarely tells you
what your application needs to do with that value. Those decisions often
end up scattered across the code that imports, edits and saves the data.
When a rule changes, it's easy to update one path and miss another.

With Tagex, you keep the choice of operation beside the field. The
implementation lives in ordinary Go code that you can test independently
and reuse across struct types. Fields that share an operation can supply
different settings without needing separate implementations.

This separation also helps when the same data needs different treatment
in different contexts. Your application chooses which operations are
available for a particular call. You can check values, transform them
in sequence or choose a different policy for the same struct at runtime.

You decide when to run Tagex. A single call can reach fields inside nested
structs and collections. When something fails, the error identifies where
processing stopped or which fields need attention. You can also arrange
for work to run only after the whole struct has passed.

## Where to go next

- **[Quickstart](quick-start.md)**. Run a range check against two
  records and change the accepted range.
- **[Architecture](architecture.md)**. Follow a field from its tag to your
  Go code and see which changes survive an error.
- **[Cookbook](cookbook.md)**. Clean imported values, select a policy at
  runtime or collect several errors in one pass.
- **[API reference](reference.md)**. Choose a processing call and look up
  [directives](directives.md), [errors](errors.md), [lifecycle hooks](hooks.md)
  or [parameters](parameters.md).

[Go package documentation](https://pkg.go.dev/github.com/tedla-brandsema/tagex@v0.5.0) · [Release history](../CHANGELOG.md)
