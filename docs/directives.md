# Directives

A directive is a named operation on a field of a particular Go type.
It can inspect the value, reject it or supply a replacement.

## Introduction

A field declaration identifies the operation to run. Your application
provides the implementation. A label such as `range` or `trim` has no
behavior until you register a directive under that name.

Here is the interface defined by Tagex. The type parameter `T` is the
type your handler receives and returns.

```go
type Directive[T any] interface {
	Name() string
	Mode() DirectiveMode
	Handle(val T) (T, error)
}
```

| Method | What Tagex uses it for |
| --- | --- |
| `Name` | The lookup name inside one registry. Return a stable name without surrounding spaces. |
| `Mode` | Whether to assign a successful result back to the field. |
| `Handle` | The operation itself. Returning an error stops the current chain. |

## Register the implementation

This fragment uses the `Car` and `RangeDirective` types from the
[Quickstart](quick-start.md#1-save-the-program).

```go
check := tagex.NewTag("check")
tagex.MustRegisterDirective(check, &RangeDirective{})
err := check.ProcessStruct(&car)
```

`check` selects the tag key. `RangeDirective.Name()` returns `range`,
so the annotation `check:"range, min=2, max=4"` selects that directive.
Tagex infers the type argument from the directive's methods.

Use a pointer to a struct even when the directive has no parameters.
Tagex calls [the parameter binder](parameters.md) before every handler,
and it requires a struct pointer. A value with value-receiver methods
can satisfy the interface yet fail when Tagex tries to bind parameters.

A blank name causes `*EmptyDirectiveNameError`. A second registration
with the same name on the same tag causes `*DuplicateDirectiveError`.
[Choose the registration function](reference.md#register-a-directive)
according to how your application should handle setup errors.

## EvalMode vs MutMode

| Mode | On a successful call to `Handle` | Typical use |
| --- | --- | --- |
| `EvalMode` | Checks the error and discards the returned value | Flag an invalid count for review |
| `MutMode` | Assigns the returned value to the field | Trim a username or cap a setting |

An error prevents assignment of that handler's return value in either
mode. `EvalMode` does not make the input immutable. A handler can still
change the contents of a map, a slice or a value behind a pointer.

For example, the [volume directive](cookbook.md#clamp-a-value-to-a-fixed-range)
supplies the closest allowed value. These methods belong to its
`ClampDirective` type.

```go
func (*ClampDirective) Mode() tagex.DirectiveMode { return tagex.MutMode }

func (d *ClampDirective) Handle(val int) (int, error) {
	return min(max(val, d.Min), d.Max), nil
}
```

## Chaining directives

Separate operations on one field with `;`. Tagex runs them from left
to right. A successful mutation becomes the input to the next operation.

For a username containing `"  Ada  "`, the [account import](cookbook.md#normalize-a-name)
can give two different results with the same three operations.

| Tag value | What happens |
| --- | --- |
| `trim;lower;maxlen, n=3` | The check receives `ada` and passes. |
| `maxlen, n=3;trim;lower` | The check receives the padded name and fails. Neither mutation runs. |

A failure stops the chain, including under `ProcessStructAll`. If a
previous operation already changed the field, its effect can remain.
See [map entries and partial changes](architecture.md#mutation-and-recovery).

Empty segments are skipped. To put a literal separator inside a parameter,
[quote its value](parameters.md#quoting-values).

## Field type and `T`

Use the field's declared type for `T`. Tagex does not convert an `int64`
field to `int` for a handler, even if its value fits. A named type such
as `type Quantity int` is distinct from `int`. A mismatch produces
`*TypeMismatchError` before `Handle` runs.

For an interface field, the handler's result type must be assignable
to that field and the current value must satisfy the handler's type.
An interface field is a traversal boundary even when its dynamic value
is a struct.

## Multiple tags in one pass

To normalize and then check each field, supply the registries in that
order. This fragment assumes `clean` and `check` are registered tags.

```go
err := tagex.ProcessStruct(&data, clean, check)
```

Tagex applies both tags to the first field before visiting the second.
If a check depends on all fields having been normalized, run two
separate passes and check the first error before starting the second.
Each pass invokes the [root hooks](hooks.md) again.

## Nested structs and collections

The walk visits exported fields in declaration order. It applies the
field's own tags before descending, even if the field is a pointer or a
collection. An untagged parent can contain tagged fields.

| Field shape | Which values Tagex visits |
| --- | --- |
| Named or embedded struct | Its exported fields |
| Pointer | The pointed-to value, if present |
| Slice or array | Elements in index order |
| Map | Values in unspecified order. Keys are skipped. |
| Interface | Only the field itself |

A tag on a slice must handle the slice. To check a field on every
element, place the tag on that field in the element type. The
[order example](cookbook.md#report-several-invalid-items) produces paths
such as `Items[2].Quantity`. A map entry might yield `ByVIN[1HGCM].Doors`.

A recursion depth limit of 1,000 bounds the walk. Pointers and collection
elements also contribute to depth. Cyclic data and sufficiently deep
acyclic data can both produce `*MaxDepthError`.

## Concurrency

Finish registration before processing. Reuse a configured `*Tag` across
goroutines with independent inputs. Leave its key and registered templates
unchanged. A handler or hook that tries to register on a tag participating
in the current call can block indefinitely.

Each directive invocation gets a shallow copy. Scalar parameters belong
to that invocation. Protect mutable state shared through maps, slices or
pointers and coordinate access to any shared input.

## Notes

- Unexported target fields are skipped. Export the field if it needs processing.
- Panics in application handlers and converters propagate to the caller.
  Return errors for expected failures.
