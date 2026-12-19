# Directives

A directive is a named, typed operation applied to a struct field. It implements
the generic `Directive[T]` interface, where `T` is the field type it handles:

```go
type Directive[T any] interface {
	Name() string
	Mode() DirectiveMode
	Handle(val T) (T, error)
}
```

- `Name()` is the identifier used in a tag value (`check:"range, ..."` selects the
  directive named `range`).
- `Mode()` decides whether `Handle`'s return value is written back (see below).
- `Handle(val T)` does the work and returns the (possibly new) value and an error.

Register a directive against a tag key, then process a struct pointer:

```go
checkTag := tagex.NewTag("check")
tagex.MustRegisterDirective(checkTag, &RangeDirective{})
err := checkTag.ProcessStruct(&car)
```

Both register functions infer `T` from the directive, so the call site needs no
explicit type argument.

`RegisterDirective` returns an error if the directive's `Name()` is blank
(`*EmptyDirectiveNameError`) or already registered on the tag
(`*DuplicateDirectiveError`) — both are setup-time programming mistakes.
`MustRegisterDirective` is the same call but panics on that error, which is what
you want for registration done once at startup (it fails fast at boot rather
than silently). Use `RegisterDirective` and handle the error only if you
register dynamically at runtime.

## EvalMode vs MutMode

`Mode()` returns one of two constants:

| Mode       | `Handle` return value | Use for                            |
| ---------- | --------------------- | ---------------------------------- |
| `EvalMode` | ignored               | validation / inspection            |
| `MutMode`  | written back to field | normalization / transformation     |

In `MutMode` the field must be settable (it is, when you pass a pointer to the
struct). A `MutMode` directive that returns a different value replaces the field:

```go
func (d *ClampDirective) Mode() tagex.DirectiveMode { return tagex.MutMode }
func (d *ClampDirective) Handle(val int) (int, error) {
	return min(max(val, d.Min), d.Max), nil // value is clamped in place
}
```

## Chaining directives

Several directives can be applied to one field by separating them with `;`. They
run **left to right**, and each `MutMode` segment's written-back value is what the
next segment sees:

```go
type User struct {
	Name string `val:"trim;length, min=3, max=20"`
}
```

Here `trim` (a `MutMode` directive) runs first and its result is what `length`
then validates. Order is significant: `trim;length, min=3` is **not** the same as
`length, min=3;trim` — the first checks the trimmed length, the second the raw
length. Stray separators are ignored, so a leading, doubled, or trailing `;`
(`;trim;;length;`) is harmless.

A chain **stops at the first failing segment** and reports that one error; later
segments do not run. Each segment uses its own per-call copy of the directive, so
chained directives never share parameter state.

Two consequences worth knowing:

- **Reserved characters.** `,` separates pairs and `;` chains directives. To use
  either literally in a parameter value — or `=`, or significant whitespace —
  wrap the value in single quotes (`pattern='\d{1,3}'`); double an interior quote
  as `''`. See [Quoting values](parameters.md#quoting-values).
- **Partial mutation under `ProcessStructAll`.** Because a chain stops mid-way on
  failure, a `MutMode` segment that already ran has still written to the field.
  Under `ProcessStructAll` (which records the error and continues to other
  fields), that field keeps its partially transformed value. `ProcessStruct`
  can also leave partial changes. See [map write-back and recovery](architecture.md#mutation-and-recovery)
  for when those changes reach the original value. Reversing the chain
  changes the input to the check and cannot guarantee an atomic update.

For a runnable program, see the [chained example](../examples/chained/).

## Field type and `T`

`Handle(val T)` fixes the field type the directive accepts. Applying a directive
to a field of a different type fails with a `*TypeMismatchError`. A directive for
`int` fields declares `Handle(val int) (int, error)`; one for `string` declares
`Handle(val string) (string, error)`.

## Multiple tags in one pass

Register directives under different keys and process them together:

```go
err := tagex.ProcessStruct(&data, checkTag, normalizeTag)
```

`Tag.ProcessStruct(&data)` is shorthand for the single-tag case.

## Nested structs and collections

Processing recurses into exported fields, descending through:

- nested structs and non-nil pointers (`Engine`, `*Engine`);
- slices and arrays of structs/pointers (`Wheels []Wheel`);
- maps with struct/pointer values (`ByVIN map[string]Car`).

Field paths in errors use dotted notation with indices for elements and keys, so
a failure deep in a collection is reported with its full path — `Wheels[2].PSI`,
`ByVIN[1HGCM].Doors`. `MutMode` directives write back through all of these,
including map values when processing of the entry completes. Map iteration order
is unspecified, so the first reported map failure can vary.

Not recursed: interface-typed fields, and map *keys*. Recursion is bounded: a
self-referential graph (a value that reaches itself through a pointer, slice, or
map) stops at a generous depth limit and returns a `*ProcessError` wrapping a
`*MaxDepthError` rather than overflowing the stack, so a sufficiently deep acyclic value can also reach the limit.

## Concurrency

A `Tag` is safe to share across goroutines once its directives are registered.
Registering directives is the only operation that mutates a `Tag`, so register
all directives during setup; after that, any number of goroutines may call
`ProcessStruct` on the same `Tag` concurrently. Per-call parameter state is kept
on a per-invocation copy of the directive, never on the shared registered
instance. The copy is shallow. Synchronize shared state behind pointers,
slices or maps yourself, and avoid concurrent writes to the same input.

## Notes

- **Unexported fields are skipped.** A tag on an unexported field is ignored —
  the same reflection limitation as `encoding/json`. Export the field for it to
  be processed.
- **Panics in your code propagate.** If your `Handle` or `ConvertParam` panics,
  Tagex does not recover it; the panic surfaces to the caller of `ProcessStruct`.
  Return an error for expected failures.
