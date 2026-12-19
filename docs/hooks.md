# Lifecycle hooks

A struct being processed can opt into callbacks that run around its directives.
Implement any subset of these interfaces on the struct (pointer receiver, since
`ProcessStruct` takes a pointer):

```go
type PreProcessor interface {
	Before() error
}

type SuccessPostProcessor interface {
	Success() error
}

type FailurePostProcessor interface {
	Failure(cause error) error
}
```

## Hook order

For valid inputs, the hooks belong to the value passed to the call.
Walking into a nested struct does not start another hook cycle.

| Event | Next step |
| --- | --- |
| `Before()` returns an error | Return immediately. No fields or post-processing hooks run. |
| `Before()` succeeds or is absent | Process the fields. |
| Field processing fails | Call `Failure(cause)` if present. Returning nil preserves the processing error. |
| All fields succeed | Call `Success()` if present. Its own error returns directly to the caller through the hook error wrappers. |

`ProcessStruct` stops at the first processing error. With
[`ProcessStructAll`](errors.md#collecting-every-error), accumulated field
errors reach `Failure` together once. A structural error stops either walk
and takes precedence over accumulated errors.

A hook error returns as a `*ProcessError` wrapping a `*HookError`. A failing
`Failure` hook also retains the original processing cause in `HookError.Cause`.
See the [execution diagram](architecture.md#execution-order).

```go
type Record struct {
	Name string `check:"audit"`
}

func (r *Record) Before() error  { log.Println("validating", r.Name); return nil }
func (r *Record) Success() error { log.Println("ok"); return nil }
func (r *Record) Failure(cause error) error {
	log.Println("rejected:", cause)
	return nil
}
```

## Using hooks without tag processing

The three interfaces are independent of directives and tags — they're just a
before/success/failure lifecycle. If a value implements them, you can run the
hooks directly, without any `Tag`, directive, or `ProcessStruct` call, via the
`Invoke*` functions:

```go
order := &Order{ /* implements PreProcessor, SuccessPostProcessor, ... */ }

if err := tagex.InvokePreProcessor(order); err != nil {
	return err
}

// ... do work ...

if err := doWork(order); err != nil {
	hookErr := tagex.InvokeFailurePostProcessor(order, err)
	return errors.Join(err, hookErr)
}
return tagex.InvokeSuccessPostProcessor(order)
```

The failure helper returns only the hook’s error. Here `errors.Join` keeps the
original work error even when the hook succeeds or is absent.

Each `Invoke*` function calls the corresponding method if the value implements
the interface and is a no-op otherwise. The value can be any type that
implements the interface — not just a struct. `ProcessStruct` runs these same
hooks automatically, so a type that implements them works both standalone and
during tag processing.
