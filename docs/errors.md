# Errors

Find the field that failed, identify the operation that failed and decide
whether to correct the input, the tag or the application code.

## Introduction

A value can fail its rule, or the rule itself can be impossible to run.
Those cases call for different fixes. Asking a user to re-enter a number
will never fix a misspelled directive.

Use `errors.As` to find the type of error and `errors.Is` to check for
a specific underlying error. A field failure normally has three layers.

| Layer | What it tells you | Example from the [Quickstart](quick-start.md#3-run-the-check) |
| --- | --- | --- |
| `*tagex.TagError` | Which tag key was selected | `check` |
| `*tagex.ProcessError` | Where processing failed | Field `Doors`, directive `range` |
| Specific cause | Why the operation failed | `*tagex.HandleError` wraps the range check's rejection of five |

## ProcessError

The following fragment assumes a configured `checkTag`, a `car` and
the standard `errors` and `log` packages. It works even when a
`TagError` surrounds the processing error.

```go
if err := checkTag.ProcessStruct(&car); err != nil {
	var pe *tagex.ProcessError
	if errors.As(err, &pe) {
		log.Printf("stage=%s field=%s directive=%s: %v",
			pe.Stage, pe.FieldPath, pe.Directive, pe.Cause)
	}
}
```

`FieldPath` can include nested fields, indices or map keys.
`Directive` and `Param` are populated when available. They can be empty,
especially when processing fails before a field is selected.

| Stage | What to inspect |
| --- | --- |
| `StageInput` | The root pointer and supplied tags |
| `StagePre` | The root's `Before` method |
| `StageParam` | Argument syntax, required values and conversion |
| `StageDirective` | The directive name, field type, handler and write-back |
| `StageStruct` | Nesting depth and possible cycles |
| `StagePost` | The root's `Success` or `Failure` method |

A direct call to [`ProcessParams`](parameters.md#using-parameters-without-directives)
returns its own errors without the processing layers above.

## Validation failures vs. framework errors

`StageDirective` alone cannot tell you whether the handler actually
ran. A `*tagex.HandleError` means `Handle` returned an error. A type
mismatch or unknown directive can prevent that call altogether.

If a handler may also fail because a service is unavailable, inspect
the handler's underlying error before telling a user to change a value.
For a handler that returns an application-defined `ErrOutOfRange`, the
following fragment identifies that specific rejection.

```go
var handler *tagex.HandleError
if errors.As(err, &handler) && errors.Is(handler, ErrOutOfRange) {
	// Ask the caller to supply a value within the allowed range.
}
```

The sample above assumes one failure. The [Quickstart](quick-start.md)
uses a formatted error instead of a sentinel. You can still inspect
`handler.Nested` or unwrap `handler` to get the original error.

## Collecting every error

Use `ProcessStructAll` to return several field errors in one call.
For example, the [order recipe](cookbook.md#report-several-invalid-items)
reports two invalid quantities with their item indices.

- Within a failing tag, later segments of the same chain are skipped.
  Other tags and fields can still run, including mutations.
- With field failures and no structural failure, Tagex passes the joined
  error to `Failure` once. If that hook is absent or returns `nil`, the
  caller receives the joined error.
- A structural failure ends the walk immediately and takes precedence
  over previously collected field errors.
- If `Failure` itself fails, inspect [`HookError.Cause`](hooks.md#when-a-hook-fails)
  to recover the original processing error.

`errors.As` on a joined error finds the first matching error. To inspect
each field, check for `interface{ Unwrap() []error }` and apply `errors.As`
to each child. Handle a non-nil, non-joined error too. Map iteration order
is unspecified, so use field paths to identify failures in map entries.

## Error types

All types below are pointers from package `tagex`. Registration errors
can occur before a walk begins.

| Type | Meaning |
| --- | --- |
| `*EmptyDirectiveNameError` | The registered name is blank. |
| `*DuplicateDirectiveError` | That registry already has a directive with this name. |
| `*InvalidTargetError` | The target is not a non-nil pointer to a struct. |
| `*NilTagError` | One of the supplied tags is nil. |
| `*ProcessError` | Describes the stage and wraps a cause. |
| `*TagError` | Identifies the key on a field and wraps its processing error. |
| `*HookError` | A lifecycle method returned an error. |
| `*DirectiveParseError` | A nonempty segment has no directive name. |
| `*UnknownDirectiveError` | The selected registry has no matching directive. |
| `*ParamParseError` | An argument lacks a valid key and value. |
| `*MissingParamError` | A required argument is missing. |
| `*ParamConflictError` | A parameter specifies both `required` and `default`. |
| `*ConversionError` | The argument could not be converted to the requested type. |
| `*UnsupportedParamTypeError` | The built-in converter cannot handle this field kind. |
| `*TypeMismatchError` | The field and handler types are incompatible. |
| `*FieldAccessError` | A field could not be read or parameter binding received an invalid target. |
| `*HandleError` | The directive's `Handle` method returned an error. |
| `*FieldSetError` | A mutation could not be written back. |
| `*MaxDepthError` | The walk exceeded its nesting limit. |

## If a rule never seems to run

A missing tag key and an unknown directive behave differently. If you
create a registry for `check` but the field uses `checks`, Tagex skips
that tag. There is no matching key. If the field uses `check` and names
an unregistered directive, the lookup returns `*UnknownDirectiveError`.

Check that the field is exported, that the tag is valid Go syntax and
that you passed the intended registry. Run `go vet ./...` from your
module folder to catch malformed Go struct tags. A test with a value that
must fail can catch a misspelled key that is otherwise legal Go.
