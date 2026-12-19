# API reference

Choose how to register a field operation, process a struct and inspect the
result. This reference covers Tagex v0.5.0.

## Introduction

A `Tag` is a registry for one struct tag key. It associates names in
your struct tags with Go implementations called directives. You build
the registry once, then pass it to the processing calls that should use
those operations.

The signatures on this page show the public API of
[package tagex](https://pkg.go.dev/github.com/tedla-brandsema/tagex@v0.5.0).
Import `github.com/tedla-brandsema/tagex` in your application and
qualify package functions with `tagex.`. For a complete program, start
with the [Quickstart](quick-start.md).

## Register a directive

```go
func NewTag(key string) *Tag
func RegisterDirective[T any](t *Tag, d Directive[T]) error
func MustRegisterDirective[T any](t *Tag, d Directive[T])
```

`NewTag("check")` creates an empty registry for the key `check`.
Register each directive as a non-nil pointer to a struct. Its `Name`
method supplies the lookup name. Tagex infers `T` from the signature
of `Handle`.

- Use `RegisterDirective` when the caller can handle a blank or duplicate
  name. It returns an error and leaves existing registrations intact.
- Use `MustRegisterDirective` when a registration mistake should stop
  startup. It panics on a registration error.

Finish registration before sharing a tag. See [field types and
registration](directives.md) and [concurrent use](directives.md#concurrency).

## Which call should I use?

```go
func (t *Tag) ProcessStruct(data any) error
func (t *Tag) ProcessStructAll(data any) error
func ProcessStruct(data any, tags ...*Tag) error
func ProcessStructAll(data any, tags ...*Tag) error
```

Pass a non-nil pointer to a struct. All four calls return `nil` on
success. Successful mutations change the supplied value in place.

| Need | Call in your application |
| --- | --- |
| Stop at the first failure for one tag | `check.ProcessStruct(&order)` |
| Report independent failures for one tag | `check.ProcessStructAll(&order)` |
| Apply two tag keys in order on each field | `tagex.ProcessStruct(&order, clean, check)` |
| Apply both keys and collect field failures | `tagex.ProcessStructAll(&order, clean, check)` |

The package functions process all selected keys on one field before
moving to the next. Passing the same registry pointer twice has the
same effect as passing it once. Two distinct registries with the same
key both run. Passing no registries still runs the root hooks and walks
the structure.

`ProcessStructAll` continues after field errors. The failing chain
stops, but later tags and fields can still change values. A structural
failure ends the walk immediately. Neither call rolls back completed
writes. See [mutation and recovery](architecture.md#mutation-and-recovery).

## Use individual parts of Tagex

| Task | API | Contract |
| --- | --- | --- |
| Fill parameters from a map | `ProcessParams(data any, args map[string]string) error` | Pass a pointer to a struct with exported `param` fields. Returns parameter errors directly. |
| Convert a primitive value | `DefaultConvert(fieldVal reflect.Value, raw string, param string) error` | Writes to a settable destination. The parameter name identifies conversion failures. |
| Report a conversion failure | `NewConversionError(field reflect.StructField, raw, target string) *ConversionError` | Uses the field's `param` tag as the parameter label. |
| Run a hook independently | [`InvokePreProcessor`, `InvokeSuccessPostProcessor` or `InvokeFailurePostProcessor`](hooks.md#using-hooks-without-tag-processing) | Calls only the requested method. An absent method returns `nil`. |

## Contracts by topic

- [Directives](directives.md) describes the interface, chains, nested fields and collections.
- [Errors](errors.md) shows how to distinguish a rejected value from a configuration failure.
- [Lifecycle hooks](hooks.md) explains when each root callback runs and which error reaches the caller.
- [Parameters](parameters.md) covers defaults, quoting, supported types and custom conversion.
