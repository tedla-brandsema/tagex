# Lifecycle hooks

Use a hook when a decision belongs to the whole value being processed,
such as queuing a job after all its fields have passed.

## Introduction

A field handler only knows whether its own operation succeeded. A later
field can still fail. A hook on the value passed to `ProcessStruct` or
`ProcessStructAll` lets you act before the field walk or after its outcome
is known. That value is called the **root**.

Implement only the methods you need. Tagex checks for these interfaces
automatically. Use pointer receivers when a hook changes the root.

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

Tagex checks the input and tag pointers first. An invalid input never
enters the hook sequence. Descending into a nested struct does not start
a second sequence.

| Event | Next step |
| --- | --- |
| `Before` returns an error | Return a `StagePre` error. Skip the walk and both later hooks. |
| `Before` succeeds or is absent | Process the fields. |
| The walk fails | Call `Failure(cause)` if present. If it returns nil, the caller still receives the original error. |
| The walk succeeds | Call `Success` if present. If it fails, return a `StagePost` error. `Failure` does not run. |

With `ProcessStructAll` the root receives the joined field errors once.
A structural failure stops the walk and takes precedence over earlier
field errors. See the [execution diagram](architecture.md#execution-order).

## When a hook fails

Tagex wraps a hook's error in a `*HookError` and then a `*ProcessError`.
If `Failure` itself fails, the caller needs to distinguish two errors.
`HookError.Err` is the hook's own error. `HookError.Cause` is the
original walk failure. Unwrapping follows `Err`.

After processing, inspect `err` as follows. This fragment uses the
standard `errors` and `log` packages.

```go
var hook *tagex.HookError
if errors.As(err, &hook) && hook.Hook == "Failure" {
	log.Printf("field processing failed: %v", hook.Cause)
	log.Printf("failure hook also failed: %v", hook.Err)
}
```

The [queue example](cookbook.md#act-on-success) demonstrates a different
case. The fields pass, but the queue operation fails. Check the return
value of the processing call before reporting success. Put cleanup that
must happen on every exit path in the caller, since neither post-processing
hook runs after a failed `Before`.

## Using hooks without tag processing

The following package functions each call one method if present. They
accept any value, return the method's own error and return `nil` if the
method is absent.

```go
func InvokePreProcessor(v any) error
func InvokeSuccessPostProcessor(v any) error
func InvokeFailurePostProcessor(v any, cause error) error
```

Use these helpers to manage your own operation. For example, inside a
function returning `error`, let `doWork(order)` perform the work.

```go
if err := tagex.InvokePreProcessor(order); err != nil {
	return err
}
if err := doWork(order); err != nil {
	hookErr := tagex.InvokeFailurePostProcessor(order, err)
	return errors.Join(err, hookErr)
}
return tagex.InvokeSuccessPostProcessor(order)
```

Here `errors.Join` preserves the work error when the failure hook succeeds
or is absent. Calling these helpers around `ProcessStruct` would run
the hooks twice.
